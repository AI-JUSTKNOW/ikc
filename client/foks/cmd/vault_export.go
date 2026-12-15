package cmd

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/foks-proj/go-foks/lib/vault"
	"github.com/foks-proj/go-foks/proto/lcl"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

type vaultExportFile struct {
	Format    string              `json:"format"`
	Host      string              `json:"host"`
	Workspace string              `json:"workspace"`
	Folder    proto.KVPath        `json:"folder"`
	Secrets   []vaultExportSecret `json:"secrets"`
}

type vaultExportSecret struct {
	Path       proto.KVPath `json:"path"`
	Checkpoint string       `json:"checkpoint"`
	Value      string       `json:"value_base64"`
}

// With a checkpoint, the agent refuses any export that differs from the
// one a trusted device saw, before it writes the file.
func exportVault(ctx context.Context, cli lcl.VaultClient, target lcl.VaultTarget, folder proto.KVPath,
	checkpoint *proto.StdHash, out string,
) error {
	dir, name := filepath.Split(out)
	if out == "-" || !filepath.IsLocal(name) || name == "." {
		return ArgsError("use --out with a new file in a private directory")
	}
	if dir == "" {
		dir = "."
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := root.Lstat(name); err == nil {
		return os.ErrExist
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	host, err := target.Actor.HostID.StringErr()
	if err != nil {
		return err
	}
	workspace, err := target.Workspace.StringErr()
	if err != nil {
		return err
	}
	var entries []lcl.VaultExportEntry
	if checkpoint != nil {
		entries, err = cli.ClientVaultExportAt(ctx, lcl.ClientVaultExportAtArg{Target: target, Folder: folder, Checkpoint: *checkpoint})
	} else {
		entries, err = cli.ClientVaultExport(ctx, lcl.ClientVaultExportArg{Target: target, Folder: folder})
	}
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return vault.ErrInvalid
	}
	doc := vaultExportFile{Format: "ikc-vault-v1", Host: host, Workspace: workspace, Folder: folder}
	for _, entry := range entries {
		doc.Secrets = append(doc.Secrets, vaultExportSecret{
			Path: entry.Path, Checkpoint: entry.Checkpoint.String(), Value: base64.StdEncoding.EncodeToString(entry.Value),
		})
	}
	return writeVaultExport(root, name, func(w io.Writer) error {
		return json.NewEncoder(w).Encode(doc)
	})
}

// Only link a complete file into place. A competing creation, including
// a symlink, must fail even after the initial destination check.
func writeVaultExport(root *os.Root, name string, write func(io.Writer) error) (err error) {
	tmp := ".ikc-export-" + rand.Text()
	f, err := newVaultExportFile(root, tmp)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Remove(tmp)) }()
	err = write(f)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return root.Link(tmp, name)
}
