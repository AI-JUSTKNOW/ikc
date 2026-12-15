package libvault

import (
	"cmp"
	"slices"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/rem"
)

// Export selects descendants with both list and read permission. The
// server receives only opaque IDs. Sort by name after the request.
func (c *Client) Export(m libclient.MetaContext, folder proto.KVPath) ([]lcl.VaultExportEntry, error) {
	return c.export(m, folder, nil)
}

// ExportAt requires an exact match to the export checkpoint from a
// trusted device. A client without local checkpoints, such as a job that
// starts with an empty home, then rejects an older signed snapshot. As
// with ReadAt, the checkpoint cannot confer access or bypass a newer
// checkpoint in the local database.
func (c *Client) ExportAt(m libclient.MetaContext, folder proto.KVPath, checkpoint proto.StdHash) ([]lcl.VaultExportEntry, error) {
	return c.export(m, folder, &checkpoint)
}

// ExportCheckpoint returns the checkpoint that ExportAt requires for the
// same folder and the same selection of paths.
func (c *Client) ExportCheckpoint(m libclient.MetaContext, folder proto.KVPath) (proto.StdHash, error) {
	entries, err := c.export(m, folder, nil)
	if err != nil {
		return proto.StdHash{}, err
	}
	return ExportDigest(folder, entries)
}

// ExportDigest hashes the folder and each exported path with its value
// checkpoint. It does not hash plaintext.
func ExportDigest(folder proto.KVPath, entries []lcl.VaultExportEntry) (proto.StdHash, error) {
	sorted := slices.SortedFunc(slices.Values(entries), func(a, b lcl.VaultExportEntry) int {
		return cmp.Compare(a.Path, b.Path)
	})
	digest := lcl.VaultExportCheckpoint{Folder: folder, Entries: make([]lcl.VaultExportCheckpointEntry, len(sorted))}
	for i, entry := range sorted {
		if entry.Checkpoint.IsZero() {
			return proto.StdHash{}, vault.ErrInvalid
		}
		digest.Entries[i] = lcl.VaultExportCheckpointEntry{Path: entry.Path, Checkpoint: entry.Checkpoint}
	}
	hash, err := core.PrefixedHash(&digest)
	if err != nil {
		return proto.StdHash{}, err
	}
	return *hash, nil
}

func (c *Client) export(m libclient.MetaContext, folder proto.KVPath, expected *proto.StdHash) ([]lcl.VaultExportEntry, error) {
	s, d, paths, err := c.descendants(m, folder, true)
	if err != nil {
		return nil, err
	}
	defer s.close()
	ids := make([]proto.VaultID, len(paths))
	for i, path := range paths {
		ids[i] = d.byPath[path].entry.Resource
	}
	if err := s.check(); err != nil {
		return nil, err
	}
	values, err := s.rpc.VaultExport(m.Ctx(), rem.VaultExportArg{
		Auth: s.auth, Workspace: s.workspace, HeadHash: d.hash, Resources: ids,
	})
	if err != nil {
		return nil, err
	}
	if len(values) != len(paths) {
		return nil, vault.ErrInvalid
	}
	out := make([]lcl.VaultExportEntry, len(paths))
	for i, path := range paths {
		r := d.byPath[path]
		if _, err := vault.ReadGrant(r.entry, s.actor.Parent.Party, s.now()); err != nil {
			return nil, err
		}
		// Verify the signature, head and requested ID at each position.
		plain, err := d.decrypt(r, &values[i], nil)
		if err != nil {
			return nil, err
		}
		hash, err := core.PrefixedHash(&values[i].Value)
		if err != nil {
			return nil, err
		}
		out[i] = lcl.VaultExportEntry{Path: path, Value: plain, Checkpoint: *hash}
	}
	// Compare before the local database records any value, as ReadAt does.
	if expected != nil {
		got, err := ExportDigest(folder, out)
		if err != nil {
			return nil, err
		}
		if expected.IsZero() || !expected.Eq(got) {
			return nil, vault.ErrStale
		}
	}
	hashes, err := s.db.ObserveVaultValues(m.Ctx(), &d.manifest.Head, values)
	if err != nil {
		return nil, err
	}
	for i, hash := range hashes {
		if !hash.Eq(out[i].Checkpoint) {
			return nil, vault.ErrInvalid
		}
	}
	slices.SortFunc(out, func(a, b lcl.VaultExportEntry) int { return cmp.Compare(a.Path, b.Path) })
	if err := s.checkListing(d, paths, true); err != nil {
		return nil, err
	}
	return out, nil
}
