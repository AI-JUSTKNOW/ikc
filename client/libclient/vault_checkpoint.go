package libclient

import (
	"bytes"
	"context"
	"database/sql"
	"errors"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
)

// CheckVaultMissing prevents a previously seen workspace from being
// reinitialized if a server subsequently reports that it does not exist.
func (d *DB) CheckVaultMissing(ctx context.Context, workspace proto.FQParty) error {
	if d.which != DbTypeHard {
		return core.DbError("vault checkpoints require the durable database")
	}
	var zero proto.VaultID
	var found bool
	err := d.db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM vault_checkpoint WHERE host=? AND workspace=? AND resource=? AND version=0)`,
		workspace.Host[:], []byte(workspace.Party), zero[:]).Scan(&found)
	if err != nil {
		return err
	}
	if found {
		return vault.ErrStale
	}
	return nil
}

// CheckVaultOwnerGen rejects a write under an owner key generation older
// than the one this client last accepted for the workspace. A row with an
// unknown generation (zero, from before the migration) does not block.
func (d *DB) CheckVaultOwnerGen(ctx context.Context, workspace proto.FQParty, gen proto.Generation) error {
	if d.which != DbTypeHard {
		return core.DbError("vault checkpoints require the durable database")
	}
	var zero proto.VaultID
	var found bool
	err := d.db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM vault_checkpoint WHERE host=? AND workspace=? AND resource=? AND version=0 AND owner_gen>?)`,
		workspace.Host[:], []byte(workspace.Party), zero[:], int64(gen)).Scan(&found)
	if err != nil {
		return err
	}
	if found {
		return vault.ErrStale
	}
	return nil
}

// CheckVaultHead reports vault.ErrStale if h would roll back or conflict
// with the pinned workspace head, without writing a new checkpoint.
func (d *DB) CheckVaultHead(ctx context.Context, h *proto.VaultHead) error {
	if d.which != DbTypeHard {
		return core.DbError("vault checkpoints require the durable database")
	}
	if h.AssertNormalized() != nil {
		return vault.ErrInvalid
	}
	hash, err := core.PrefixedHash(h)
	if err != nil {
		return err
	}
	var zero proto.VaultID
	var rev, gen int64
	var digest []byte
	err = d.db.QueryRowContext(ctx, `SELECT revision, digest, owner_gen
		FROM vault_checkpoint WHERE host=? AND workspace=? AND resource=? AND version=0`,
		h.Workspace.Host[:], []byte(h.Workspace.Party), zero[:]).Scan(&rev, &digest, &gen)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if gen > int64(h.OwnerGen) || rev > int64(h.Revision) ||
		(rev == int64(h.Revision) && !bytes.Equal(digest, hash[:])) {
		return vault.ErrStale
	}
	return nil
}

// migrateVaultCheckpoint adds owner_gen to a database created before the
// column existed. CREATE TABLE IF NOT EXISTS leaves such a table unchanged.
// Old rows get zero, which means unknown. The next accepted head sets it.
// The schema statements before this one already hold the write lock, so
// a second process waits and then finds the column.
func migrateVaultCheckpoint(ctx context.Context, tx *sql.Tx) error {
	var found bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM pragma_table_info('vault_checkpoint') WHERE name='owner_gen')`).Scan(&found)
	if err != nil || found {
		return err
	}
	_, err = tx.ExecContext(ctx, `ALTER TABLE vault_checkpoint
		ADD COLUMN owner_gen INTEGER NOT NULL DEFAULT 0`)
	return err
}

// ObserveVaultHead records a verified owner signature, even for a client
// that no longer has a grant. The pins survive clearing the soft cache.
// A head signed by an older owner key generation than the pinned one is a
// rollback, even with a larger revision. Such a head returns vault.ErrStale.
func (d *DB) ObserveVaultHead(ctx context.Context, h *proto.VaultHead) error {
	if h.AssertNormalized() != nil {
		return vault.ErrInvalid
	}
	hash, err := core.PrefixedHash(h)
	if err != nil {
		return err
	}
	return d.observeVault(ctx, d.db, h, *hash, proto.VaultID{}, 0, *hash)
}

// ObserveVaultValue accepts an authenticated value only while its policy
// is still current. The caller verifies the signature and opens the box first.
func (d *DB) ObserveVaultValue(ctx context.Context, h *proto.VaultHead, v *proto.VaultValue) error {
	_, err := d.observeValue(ctx, d.db, h, v)
	return err
}

// ObserveVaultValues compares a complete export with the local checkpoints
// in one transaction. A conflict on any value rejects the entire export.
// As with ObserveVaultValue, verify and decrypt all records first.
func (d *DB) ObserveVaultValues(ctx context.Context, h *proto.VaultHead, values []proto.SignedVaultValue) (hashes []proto.StdHash, err error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if e := tx.Rollback(); e != nil && !errors.Is(e, sql.ErrTxDone) {
			err = errors.Join(err, e)
		}
	}()
	hashes = make([]proto.StdHash, len(values))
	for i := range values {
		hashes[i], err = d.observeValue(ctx, tx, h, &values[i].Value)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return hashes, nil
}

type vaultExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (d *DB) observeValue(ctx context.Context, db vaultExecer, h *proto.VaultHead, v *proto.VaultValue) (proto.StdHash, error) {
	if h.AssertNormalized() != nil || v.AssertNormalized() != nil {
		return proto.StdHash{}, vault.ErrInvalid
	}
	headHash, err := core.PrefixedHash(h)
	if err != nil {
		return proto.StdHash{}, err
	}
	if !headHash.Eq(v.HeadHash) {
		return proto.StdHash{}, vault.ErrInvalid
	}
	hash, err := core.PrefixedHash(v)
	if err != nil {
		return proto.StdHash{}, err
	}
	return *hash, d.observeVault(ctx, db, h, v.HeadHash, v.Resource, v.Version, *hash)
}

func (d *DB) observeVault(ctx context.Context, db vaultExecer, h *proto.VaultHead, head proto.StdHash,
	resource proto.VaultID, version proto.KVVersion, hash proto.StdHash,
) error {
	if d.which != DbTypeHard {
		return core.DbError("vault checkpoints require the durable database")
	}
	if !h.OwnerGen.IsValid() {
		return vault.ErrInvalid
	}
	var zero proto.VaultID
	// Do the comparison and write in one SQLite statement. Two clients
	// can share a home. An equal counter is valid only for the same bytes.
	// The owner key generation never decreases. A retired key can sign a
	// larger revision, so the revision alone cannot detect a rollback.
	result, err := db.ExecContext(ctx, `
		INSERT INTO vault_checkpoint (host, workspace, resource, revision, version, digest, owner_gen)
		SELECT ?1, ?2, ?3, ?4, ?5, ?6, ?8
		WHERE ?5 = 0 OR EXISTS (
			SELECT 1 FROM vault_checkpoint
			WHERE host=?1 AND workspace=?2 AND resource=?9 AND version=0 AND revision=?4 AND digest=?7
				AND (owner_gen = 0 OR owner_gen = ?8)
		)
		ON CONFLICT (host, workspace, resource) DO UPDATE
			SET revision=excluded.revision, version=excluded.version, digest=excluded.digest,
				owner_gen=excluded.owner_gen
		WHERE excluded.owner_gen >= owner_gen AND (excluded.revision > revision
			OR (excluded.revision = revision AND excluded.version > version)
			OR (excluded.revision = revision AND excluded.version = version AND excluded.digest = digest))`,
		h.Workspace.Host[:], []byte(h.Workspace.Party), resource[:], h.Revision, version, hash[:], head[:],
		int64(h.OwnerGen), zero[:])
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return vault.ErrStale
	}
	return nil
}
