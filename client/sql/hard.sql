
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS global_kv (
    key TEXT NOT NULL PRIMARY KEY,
    val BLOB,
    ctime INTEGER NOT NULL,
    mtime INTEGER NOT NULL
) STRICT;

CREATE TABLE IF NOT EXISTS global_set (
    key TEXT NOT NULL,
    hash BLOB NOT NULL,
    val BLOB NOT NULL,
    ctime INTEGER NOT NULL,
    PRIMARY KEY(key, hash)
) STRICT;

CREATE TABLE IF NOT EXISTS scope (
    id INTEGER NOT NULL PRIMARY KEY,
    label BLOB NOT NULL
) STRICT;

CREATE UNIQUE INDEX IF NOT EXISTS scope_idx ON scope(label);

CREATE TABLE IF NOT EXISTS scoped_data (
    scope_id INTEGER NOT NULL,
    typ INTEGER NOT NULL,
    key BLOB NOT NULL,
    val BLOB,
    ctime INTEGER NOT NULL,
    mtime INTEGER NOT NULL,
    PRIMARY KEY (scope_id, typ, key),
    FOREIGN KEY(scope_id) REFERENCES scope(id)
) STRICT;

CREATE TABLE IF NOT EXISTS scoped_counters (
    scope_id INTEGER NOT NULL,
    typ INTEGER NOT NULL,
    val INTEGER NOT NULL,
    ctime INTEGER NOT NULL,
    mtime INTEGER NOT NULL,
    PRIMARY KEY (scope_id, typ),
    FOREIGN KEY(scope_id) REFERENCES scope(id)
) STRICT;

-- A zero resource ID records the workspace head. Other rows record the
-- last authenticated version of a value. No keys, paths or values live here.
-- owner_gen is the owner key generation that signed the head. Zero means
-- unknown: initDB adds the column to older databases with that value.
CREATE TABLE IF NOT EXISTS vault_checkpoint (
    host BLOB NOT NULL,
    workspace BLOB NOT NULL,
    resource BLOB NOT NULL,
    revision INTEGER NOT NULL,
    version INTEGER NOT NULL,
    digest BLOB NOT NULL,
    owner_gen INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (host, workspace, resource)
) STRICT;

INSERT OR IGNORE INTO scope (id, label) VALUES (0, X'00')
