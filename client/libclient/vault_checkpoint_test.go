package libclient

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/lib/vault"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/stretchr/testify/require"
)

func TestIkcVaultCheckpointsSurviveRestart(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "hard.db")
	open := func() *DB {
		db, err := NewDBs().Get(ctx, DbTypeHard, path, "", nil)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.db.Close()) })
		return db
	}
	ws := proto.FQParty{Host: core.RandomHostID(), Party: core.RandomUID().ToPartyID()}
	h := proto.VaultHead{Workspace: ws, Revision: 1, DirectoryHash: proto.StdHash{1}, OwnerGen: proto.FirstGeneration}
	hash, err := core.PrefixedHash(&h)
	require.NoError(t, err)
	v := proto.VaultValue{
		HeadHash: *hash, Resource: proto.VaultID{1}, Writer: ws.Party, Version: 1,
		Data: proto.NewSecretBoxWithNacl(proto.NaclSecretBox{}),
	}
	first := open()
	require.NoError(t, first.CheckVaultMissing(ctx, ws))
	require.ErrorIs(t, first.ObserveVaultValue(ctx, &h, &v), vault.ErrStale)
	require.NoError(t, first.ObserveVaultHead(ctx, &h))
	require.NoError(t, first.ObserveVaultValue(ctx, &h, &v))
	v2 := v
	v2.Version++
	require.NoError(t, first.ObserveVaultValue(ctx, &h, &v2))
	require.NoError(t, first.db.Close())

	second := open()
	require.ErrorIs(t, second.CheckVaultMissing(ctx, ws), vault.ErrStale)
	require.NoError(t, second.ObserveVaultHead(ctx, &h))
	require.NoError(t, second.ObserveVaultValue(ctx, &h, &v2))
	require.ErrorIs(t, second.ObserveVaultValue(ctx, &h, &v), vault.ErrStale)
	// A stale second record must not leave the first checkpoint behind.
	firstValue := v2
	firstValue.Resource = proto.VaultID{2}
	batch := []proto.SignedVaultValue{{Value: firstValue}, {Value: v}}
	points, err := second.ObserveVaultValues(ctx, &h, batch)
	require.ErrorIs(t, err, vault.ErrStale)
	require.Empty(t, points)
	firstValue.Version--
	require.NoError(t, second.ObserveVaultValue(ctx, &h, &firstValue))
	batch[1].Value = v2
	points, err = second.ObserveVaultValues(ctx, &h, batch)
	require.NoError(t, err)
	require.Len(t, points, 2)
	require.NotEqual(t, points[0], points[1])
	require.ErrorIs(t, second.ObserveVaultValue(ctx, &h, &firstValue), vault.ErrStale)
	v2.Writer = core.RandomUID().ToPartyID()
	require.ErrorIs(t, second.ObserveVaultValue(ctx, &h, &v2), vault.ErrStale)
	conflict := h
	conflict.DirectoryHash = proto.StdHash{2}
	require.ErrorIs(t, second.ObserveVaultHead(ctx, &conflict), vault.ErrStale)

	// A second connection observes a rotation while a read is in flight.
	third := open()
	next := conflict
	next.Revision++
	require.NoError(t, third.ObserveVaultHead(ctx, &next))
	require.ErrorIs(t, second.ObserveVaultHead(ctx, &h), vault.ErrStale)
	v.Version = 3
	require.ErrorIs(t, second.ObserveVaultValue(ctx, &h, &v), vault.ErrStale)
	newHash, err := core.PrefixedHash(&next)
	require.NoError(t, err)
	v.Version, v.HeadHash = 1, *newHash
	require.NoError(t, second.ObserveVaultValue(ctx, &next, &v))

	// The same local party ID on another host has its own history.
	h.Workspace.Host = core.RandomHostID()
	require.NoError(t, second.CheckVaultMissing(ctx, h.Workspace))
	require.NoError(t, second.ObserveVaultHead(ctx, &h))
}

// KB-KEYS-03: A retired owner key can sign a larger revision. The pinned
// owner key generation must reject it, also for a database that was
// created before the column existed.
func TestIkcVaultCheckpointOwnerGen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "hard.db")
	ws := proto.FQParty{Host: core.RandomHostID(), Party: core.RandomUID().ToPartyID()}
	h := proto.VaultHead{Workspace: ws, Revision: 1, DirectoryHash: proto.StdHash{1}, OwnerGen: 2}
	hash, err := core.PrefixedHash(&h)
	require.NoError(t, err)

	// The table definition and row of a client before the migration.
	legacy, err := sql.Open("sqlite3", path)
	require.NoError(t, err)
	_, err = legacy.ExecContext(ctx, `CREATE TABLE vault_checkpoint (
		host BLOB NOT NULL, workspace BLOB NOT NULL, resource BLOB NOT NULL,
		revision INTEGER NOT NULL, version INTEGER NOT NULL, digest BLOB NOT NULL,
		PRIMARY KEY (host, workspace, resource)) STRICT`)
	require.NoError(t, err)
	_, err = legacy.ExecContext(ctx, `INSERT INTO vault_checkpoint VALUES (?, ?, ?, 1, 0, ?)`,
		ws.Host[:], []byte(ws.Party), make([]byte, len(proto.VaultID{})), hash[:])
	require.NoError(t, err)
	legacyVal := proto.VaultValue{
		HeadHash: *hash, Resource: proto.VaultID{9}, Writer: ws.Party, Version: 1,
		Data: proto.NewSecretBoxWithNacl(proto.NaclSecretBox{}),
	}
	legacyValHash, err := core.PrefixedHash(&legacyVal)
	require.NoError(t, err)
	_, err = legacy.ExecContext(ctx, `INSERT INTO vault_checkpoint VALUES (?, ?, ?, 1, 1, ?)`,
		ws.Host[:], []byte(ws.Party), legacyVal.Resource[:], legacyValHash[:])
	require.NoError(t, err)
	require.NoError(t, legacy.Close())

	open := func() *DB {
		db, err := NewDBs().Get(ctx, DbTypeHard, path, "", nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.db.Close() })
		return db
	}
	pinned := func(db *DB) (rev proto.KVVersion, gen proto.Generation) {
		t.Helper()
		err := db.db.QueryRowContext(ctx, `SELECT revision, owner_gen FROM vault_checkpoint
			WHERE host=? AND workspace=? AND version=0`, ws.Host[:], []byte(ws.Party)).Scan(&rev, &gen)
		require.NoError(t, err)
		return rev, gen
	}
	db := open()
	rev, gen := pinned(db)
	require.Equal(t, proto.KVVersion(1), rev)
	require.Equal(t, proto.Generation(0), gen, "a migrated row has an unknown generation")
	// An unknown generation does not block, and the old pin still holds.
	require.NoError(t, db.CheckVaultOwnerGen(ctx, ws, proto.FirstGeneration))
	require.NoError(t, db.CheckVaultHead(ctx, &h))
	_, gen = pinned(db)
	require.Equal(t, proto.Generation(0), gen, "CheckVaultHead must not mutate the checkpoint")
	conflict := h
	conflict.DirectoryHash = proto.StdHash{2}
	require.ErrorIs(t, db.CheckVaultHead(ctx, &conflict), vault.ErrStale)
	require.ErrorIs(t, db.ObserveVaultHead(ctx, &conflict), vault.ErrStale)

	// The next accepted head and value pin their generation.
	require.NoError(t, db.ObserveVaultHead(ctx, &h))
	require.NoError(t, db.ObserveVaultValue(ctx, &h, &legacyVal))
	rev, gen = pinned(db)
	require.Equal(t, proto.KVVersion(1), rev)
	require.Equal(t, proto.Generation(2), gen)
	var valGen proto.Generation
	err = db.db.QueryRowContext(ctx, `SELECT owner_gen FROM vault_checkpoint
		WHERE host=? AND workspace=? AND resource=?`, ws.Host[:], []byte(ws.Party), legacyVal.Resource[:]).Scan(&valGen)
	require.NoError(t, err)
	require.Equal(t, proto.Generation(2), valGen)

	// A larger revision from the retired generation is a rollback.
	downgrade := h
	downgrade.Revision, downgrade.OwnerGen = 2, proto.FirstGeneration
	require.ErrorIs(t, db.CheckVaultHead(ctx, &downgrade), vault.ErrStale)
	require.ErrorIs(t, db.ObserveVaultHead(ctx, &downgrade), vault.ErrStale)
	downHash, err := core.PrefixedHash(&downgrade)
	require.NoError(t, err)
	value := proto.VaultValue{
		HeadHash: *downHash, Resource: proto.VaultID{1}, Writer: ws.Party, Version: 1,
		Data: proto.NewSecretBoxWithNacl(proto.NaclSecretBox{}),
	}
	require.ErrorIs(t, db.ObserveVaultValue(ctx, &downgrade, &value), vault.ErrStale)
	points, err := db.ObserveVaultValues(ctx, &downgrade, []proto.SignedVaultValue{{Value: value}})
	require.ErrorIs(t, err, vault.ErrStale)
	require.Empty(t, points)
	// A value whose HeadHash does not match the supplied head is invalid.
	mismatched := h
	mismatched.OwnerGen = proto.FirstGeneration
	require.ErrorIs(t, db.ObserveVaultValue(ctx, &mismatched, &legacyVal), vault.ErrInvalid)
	rev, gen = pinned(db)
	require.Equal(t, proto.KVVersion(1), rev)
	require.Equal(t, proto.Generation(2), gen)
	require.ErrorIs(t, db.CheckVaultOwnerGen(ctx, ws, proto.FirstGeneration), vault.ErrStale)
	require.NoError(t, db.CheckVaultOwnerGen(ctx, ws, 2))
	require.NoError(t, db.CheckVaultOwnerGen(ctx, ws, 3))
	invalid := h
	invalid.OwnerGen = 0
	require.ErrorIs(t, db.CheckVaultHead(ctx, &invalid), vault.ErrInvalid)
	require.ErrorIs(t, db.ObserveVaultHead(ctx, &invalid), vault.ErrInvalid)

	// A newer generation advances the pin. The migration runs again
	// without error and the pin survives a restart.
	next := h
	next.Revision, next.OwnerGen = 2, 3
	require.NoError(t, db.CheckVaultHead(ctx, &next))
	require.NoError(t, db.ObserveVaultHead(ctx, &next))
	require.NoError(t, db.db.Close())
	db = open()
	rev, gen = pinned(db)
	require.Equal(t, proto.KVVersion(2), rev)
	require.Equal(t, proto.Generation(3), gen)
	downgrade.Revision, downgrade.OwnerGen = 3, 2
	require.ErrorIs(t, db.CheckVaultHead(ctx, &downgrade), vault.ErrStale)
	require.ErrorIs(t, db.ObserveVaultHead(ctx, &downgrade), vault.ErrStale)
	require.ErrorIs(t, db.CheckVaultOwnerGen(ctx, ws, 2), vault.ErrStale)
	// Another workspace keeps its own pin, and CheckVaultHead does not create one.
	other := next
	other.Workspace.Party = core.RandomUID().ToPartyID()
	other.OwnerGen = proto.FirstGeneration
	require.NoError(t, db.CheckVaultHead(ctx, &other))
	require.NoError(t, db.CheckVaultMissing(ctx, other.Workspace))
	require.NoError(t, db.ObserveVaultHead(ctx, &other))
	require.ErrorIs(t, db.CheckVaultMissing(ctx, other.Workspace), vault.ErrStale)
}
