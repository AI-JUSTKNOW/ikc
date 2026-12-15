package libvault

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/kv"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/rem"
	"golang.org/x/text/unicode/norm"
)

// There is one spelling per path. Never clean, decode or follow a link
// while deciding if a path falls within a grant.
//
// validPath applies to new secret names and new grant paths. An owner
// must be able to tell two names apart when reviewing a grant, so the
// name must not contain invisible or blank characters, and no segment
// may start or end with a space.
func validPath(path proto.KVPath) bool {
	if !storedPath(path) || strings.IndexFunc(string(path), hiddenRune) >= 0 {
		return false
	}
	for part := range strings.SplitSeq(string(path)[1:], "/") {
		if strings.TrimSpace(part) != part {
			return false
		}
	}
	return true
}

// CheckNewPath checks a proposed name before the CLI sends it to the agent.
// A legacy path can exist in the directory but cannot receive a new grant.
func CheckNewPath(path proto.KVPath) error {
	if !validPath(path) {
		return vault.ErrInvalid
	}
	return nil
}

// storedPath is the grammar that earlier clients accepted. Use it only to
// parse signed directories and to look up names that exist already, so
// that owners can still read, revoke and delete them.
func storedPath(path proto.KVPath) bool {
	p := string(path)
	if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "\\%") ||
		!utf8.ValidString(p) || !norm.NFC.IsNormalString(p) || strings.IndexFunc(p, func(r rune) bool {
		return !unicode.IsPrint(r)
	}) >= 0 {
		return false
	}
	for part := range strings.SplitSeq(p[1:], "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// hiddenRune reports printable runes that display as nothing or as blank
// space: default-ignorable code points, including variation selectors and
// Hangul fillers, and the blank Braille pattern.
func hiddenRune(r rune) bool {
	return r == '\u2800' || unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// DisplayPath returns a valid printable ASCII path unchanged. It quotes
// any other path and escapes each non-ASCII rune, so names that look the
// same on a terminal print differently. A plain path starts with "/" and
// a quoted path starts with a double quote.
func DisplayPath(path proto.KVPath) string {
	if validPath(path) && strings.IndexFunc(string(path), func(r rune) bool { return r < ' ' || r > '~' }) < 0 {
		return string(path)
	}
	return strconv.QuoteToASCII(string(path))
}

func beneath(path, folder proto.KVPath) bool {
	return strings.HasPrefix(string(path), string(folder)+"/")
}

type resource struct {
	entry *proto.VaultEntry
	grant *proto.VaultShare
	seed  proto.SecretSeed32
}

type directory struct {
	manifest proto.VaultManifest
	issuer   *core.SPSBoxer
	key      core.SharedPrivateSuiter
	hash     proto.StdHash
	byPath   map[proto.KVPath]resource
}

// A recipient without list access can check a known path against the
// sealed digest. Such a recipient can still guess candidate names.
func matchPath(p *proto.VaultKeyPayload, list bool, requested proto.KVPath) (bool, error) {
	if list {
		if !storedPath(p.Path) || !p.PathHash.IsZero() {
			return false, vault.ErrInvalid
		}
		return true, nil
	}
	if p.Path != "" || p.PathHash.IsZero() {
		return false, vault.ErrInvalid
	}
	if requested == "" {
		return false, nil
	}
	want := p.PathHash
	p.Path, p.PathHash = requested, proto.StdHash{}
	got, err := core.PrefixedHash(p)
	if err != nil {
		return false, err
	}
	return want.Eq(*got), nil
}

func (s *session) describe(requested proto.KVPath, allowRetired bool) (*directory, error) {
	manifest, err := s.rpc.VaultDescribe(s.m.Ctx(), rem.VaultDescribeArg{Auth: s.auth, Workspace: s.workspace})
	if err != nil {
		return nil, err
	}
	issuer, key, err := s.openKeys(manifest.Head.OwnerGen)
	if err != nil {
		if errors.Is(err, vault.ErrRekey) && manifest.Head.OwnerGen.IsValid() {
			if cerr := s.db.CheckVaultOwnerGen(s.m.Ctx(), s.workspace, manifest.Head.OwnerGen); cerr != nil {
				return nil, cerr
			}
		}
		return nil, err
	}
	hash, err := vault.VerifyManifest(s.workspace, issuer.VerifyKey, &manifest)
	if err != nil {
		return nil, err
	}
	head := &manifest.Head
	if head.OwnerGen != s.owner.Gen && !allowRetired {
		// Reject rollbacks with ErrStale without pinning a retired head
		// that this operation refuses to adopt.
		if err := s.db.CheckVaultHead(s.m.Ctx(), head); err != nil {
			return nil, err
		}
		return nil, vault.ErrRekey
	}
	// Record authenticated revocations too. The server may withhold
	// access, but it cannot authorize an older directory on this client.
	if err := s.db.ObserveVaultHead(s.m.Ctx(), head); err != nil {
		return nil, err
	}
	if manifest.Directory == nil {
		return nil, vault.ErrDenied
	}
	d := &directory{manifest: manifest, issuer: issuer, key: key, hash: hash, byPath: make(map[proto.KVPath]resource)}
	actorKey := s.actor.VerifyKey
	if s.manages() {
		actorKey = issuer.VerifyKey
	}
	membership, err := s.membership(s.actor.Parent)
	if err != nil {
		return nil, err
	}
	now := s.now()
	for i := range manifest.Directory.Entries {
		entry := &manifest.Directory.Entries[i]
		share, err := vault.DirectoryGrant(entry, s.actor.Parent.Party, now)
		if err != nil {
			continue
		}
		if !share.VerifyKey.Eq(actorKey) || share.Membership != membership {
			return nil, vault.ErrRekey
		}
		box, err := vault.HybridBox(share.KeyBox)
		if err != nil {
			return nil, err
		}
		r := resource{entry: entry, grant: share}
		var path proto.KVPath
		if share.KeyBox.T == proto.VaultBoxType_NAME {
			var p proto.VaultNamePayload
			if _, err := key.UnboxFor(&p, box, issuer); err != nil {
				return nil, err
			}
			if !p.Workspace.Eq(s.workspace) || p.Revision != head.Revision || p.Resource != entry.Resource ||
				!p.Recipient.Eq(s.actor.Parent.Party) || !storedPath(p.Path) {
				return nil, vault.ErrInvalid
			}
			path = p.Path
		} else {
			var p proto.VaultKeyPayload
			if _, err := key.UnboxFor(&p, box, issuer); err != nil {
				return nil, err
			}
			if !p.Workspace.Eq(s.workspace) || p.Revision != head.Revision ||
				p.Resource != entry.Resource || !p.Recipient.Eq(s.actor.Parent.Party) ||
				p.Seed == (proto.SecretSeed32{}) {
				return nil, vault.ErrInvalid
			}
			match, err := matchPath(&p, share.List, requested)
			if err != nil {
				return nil, err
			}
			if !match {
				continue
			}
			path, r.seed = p.Path, p.Seed
		}
		if _, exists := d.byPath[path]; exists {
			return nil, vault.ErrInvalid
		}
		d.byPath[path] = r
	}
	return d, nil
}

func (s *session) fetch(d *directory, r resource, expected *proto.StdHash) (proto.SignedVaultValue, []byte, error) {
	if _, err := vault.ReadGrant(r.entry, s.actor.Parent.Party, s.now()); err != nil {
		return proto.SignedVaultValue{}, nil, err
	}
	signed, err := s.rpc.VaultGet(s.m.Ctx(), rem.VaultGetArg{
		Auth: s.auth, Workspace: s.workspace, HeadHash: d.hash, Resource: r.entry.Resource,
	})
	if err != nil {
		return signed, nil, err
	}
	plain, err := d.decrypt(r, &signed, expected)
	if err != nil {
		return signed, nil, err
	}
	if _, err := vault.ReadGrant(r.entry, s.actor.Parent.Party, s.now()); err != nil {
		return signed, nil, err
	}
	if err := s.db.ObserveVaultValue(s.m.Ctx(), &d.manifest.Head, &signed.Value); err != nil {
		return signed, nil, err
	}
	if err := s.checkRead(r); err != nil {
		return signed, nil, err
	}
	return signed, plain, nil
}

// The checkpoint write and the unlock guard can both block. Check the
// path grant again before returning plaintext or a checkpoint digest.
func (s *session) checkRead(r resource) error {
	if err := s.check(); err != nil {
		return err
	}
	_, err := vault.ReadGrant(r.entry, s.actor.Parent.Party, s.now())
	return err
}

func (d *directory) decrypt(r resource, signed *proto.SignedVaultValue, expected *proto.StdHash) (proto.VaultPlaintext, error) {
	if err := vault.VerifyValue(d.hash, r.entry, signed); err != nil {
		return nil, err
	}
	if expected != nil {
		hash, err := core.PrefixedHash(&signed.Value)
		if err != nil {
			return nil, err
		}
		if expected.IsZero() || !expected.Eq(*hash) {
			return nil, vault.ErrStale
		}
	}
	var plain proto.VaultPlaintext
	if err := kv.NewKeyBundle(&r.seed).Unbox(&plain, signed.Value.Data); err != nil {
		return nil, err
	}
	return plain, nil
}

// Successful lookups and listings transfer the open session to the caller.
func (c *Client) lookup(m libclient.MetaContext, path proto.KVPath, allowRetired bool) (*session, *directory, resource, error) {
	if !storedPath(path) {
		return nil, nil, resource{}, vault.ErrInvalid
	}
	s, err := c.session(m)
	if err != nil {
		return nil, nil, resource{}, err
	}
	d, err := s.describe(path, allowRetired)
	if err != nil {
		s.close()
		return nil, nil, resource{}, err
	}
	r, ok := d.byPath[path]
	if !ok {
		s.close()
		return nil, nil, resource{}, vault.ErrDenied
	}
	return s, d, r, nil
}

func (c *Client) descendants(m libclient.MetaContext, folder proto.KVPath, needRead bool) (*session, *directory, []proto.KVPath, error) {
	if folder != "/" && !storedPath(folder) {
		return nil, nil, nil, vault.ErrInvalid
	}
	s, err := c.session(m)
	if err != nil {
		return nil, nil, nil, err
	}
	d, err := s.describe("", true)
	if err != nil {
		s.close()
		return nil, nil, nil, err
	}
	var paths []proto.KVPath
	for path, r := range d.byPath {
		if !r.grant.List || (folder != "/" && !beneath(path, folder)) {
			continue
		}
		if needRead && r.grant.KeyBox.T == proto.VaultBoxType_NAME {
			continue
		}
		if _, err := vault.DirectoryGrant(r.entry, s.actor.Parent.Party, s.now()); err != nil {
			s.close()
			return nil, nil, nil, err
		}
		paths = append(paths, path)
	}
	if len(paths) == 0 {
		s.close()
		return nil, nil, nil, vault.ErrDenied
	}
	return s, d, paths, nil
}

// List returns only descendant paths for which this identity has list access.
func (c *Client) List(m libclient.MetaContext, folder proto.KVPath) ([]proto.KVPath, error) {
	s, d, paths, err := c.descendants(m, folder, false)
	if err != nil {
		return nil, err
	}
	defer s.close()
	slices.Sort(paths)
	if err := s.checkListing(d, paths, false); err != nil {
		return nil, err
	}
	return paths, nil
}

// Selection, decryption and the session guard may take time. Recheck
// every selected permission at one instant before returning any result.
func (s *session) checkListing(d *directory, paths []proto.KVPath, needRead bool) error {
	if err := s.check(); err != nil {
		return err
	}
	grant := vault.DirectoryGrant
	if needRead {
		grant = vault.ReadGrant
	}
	now := s.now()
	for _, path := range paths {
		share, err := grant(d.byPath[path].entry, s.actor.Parent.Party, now)
		if err != nil {
			return err
		}
		if !share.List {
			return vault.ErrDenied
		}
	}
	return nil
}

func (c *Client) Read(m libclient.MetaContext, path proto.KVPath) ([]byte, error) {
	return c.read(m, path, nil)
}

// ReadAt requires an exact match to a trusted device's checkpoint. It
// cannot confer access or bypass a newer checkpoint in the local database.
func (c *Client) ReadAt(m libclient.MetaContext, path proto.KVPath, checkpoint proto.StdHash) ([]byte, error) {
	return c.read(m, path, &checkpoint)
}

func (c *Client) read(m libclient.MetaContext, path proto.KVPath, checkpoint *proto.StdHash) ([]byte, error) {
	s, d, r, err := c.lookup(m, path, true)
	if err != nil {
		return nil, err
	}
	defer s.close()
	_, value, err := s.fetch(d, r, checkpoint)
	return value, err
}

// Checkpoint returns a digest of the authenticated ciphertext record, not
// of the plaintext. Its head hash binds the workspace and signed directory.
func (c *Client) Checkpoint(m libclient.MetaContext, path proto.KVPath) (proto.StdHash, error) {
	var zero proto.StdHash
	s, d, r, err := c.lookup(m, path, true)
	if err != nil {
		return zero, err
	}
	defer s.close()
	signed, _, err := s.fetch(d, r, nil)
	if err != nil {
		return zero, err
	}
	hash, err := core.PrefixedHash(&signed.Value)
	if err != nil {
		return zero, err
	}
	if err := s.checkRead(r); err != nil {
		return zero, err
	}
	return *hash, nil
}

func (s *session) seal(head proto.StdHash, id proto.VaultID, version proto.KVVersion,
	seed proto.SecretSeed32, data []byte,
) (proto.SignedVaultValue, error) {
	var signed proto.SignedVaultValue
	plain := proto.VaultPlaintext(data)
	box, err := kv.NewKeyBundle(&seed).Box(&plain)
	if err != nil {
		return signed, err
	}
	signed.Value = proto.VaultValue{
		HeadHash: head, Resource: id, Version: version, Writer: s.actor.Parent.Party, Data: *box,
	}
	if err := signed.Value.AssertNormalized(); err != nil {
		return signed, err
	}
	sig, err := s.key.Sign(&signed.Value)
	if err != nil {
		return signed, err
	}
	signed.Sig = *sig
	return signed, nil
}

// Update changes one existing value. The current head and value version
// are preconditions, so a stale writer cannot undo a concurrent change.
func (c *Client) Update(m libclient.MetaContext, path proto.KVPath, data []byte) error {
	s, d, r, err := c.lookup(m, path, false)
	if err != nil {
		return err
	}
	defer s.close()
	if s.owner.Gen != d.manifest.Head.OwnerGen {
		return vault.ErrRekey
	}
	if err := vault.AuthorizeUpdate(r.entry, s.actor.Parent.Party, s.now()); err != nil {
		return err
	}
	// Refresh the recipients before encrypting anything with the old seed.
	// If a user left the team or rotated keys, the owner must rekey first.
	for _, share := range r.entry.Shares {
		if share.Recipient.Eq(c.workspace.Party) || share.Recipient.Eq(s.actor.Parent.Party) {
			continue
		}
		user := proto.FQParty{Host: c.workspace.Host, Party: share.Recipient}
		membership, err := s.membership(user)
		if err != nil || membership != share.Membership {
			return vault.ErrRekey
		}
		key, err := s.userKey(*user.FQUser())
		if err != nil {
			return err
		}
		if !key.VerifyKey.Eq(share.VerifyKey) {
			return vault.ErrRekey
		}
	}
	prev, _, err := s.fetch(d, r, nil)
	if err != nil {
		return err
	}
	next, err := s.seal(d.hash, r.entry.Resource, prev.Value.Version+1, r.seed, data)
	if err != nil {
		return err
	}
	if err := vault.AuthorizeUpdate(r.entry, s.actor.Parent.Party, s.now()); err != nil {
		return err
	}
	if err := s.check(); err != nil {
		return err
	}
	if err := s.rpc.VaultUpdate(m.Ctx(), rem.VaultUpdateArg{Auth: s.auth, Workspace: s.workspace, Next: next}); err != nil {
		return err
	}
	return s.db.ObserveVaultValue(m.Ctx(), &d.manifest.Head, &next.Value)
}
