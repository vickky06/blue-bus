package store

import (
	"database/sql"
	"sync"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS agents (
    id        TEXT     PRIMARY KEY,
    role      TEXT     NOT NULL,
    last_seen DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS messages (
    id         TEXT     PRIMARY KEY,
    thread_id  TEXT     NOT NULL DEFAULT '',
    from_role  TEXT     NOT NULL,
    to_role    TEXT     NOT NULL,
    body       TEXT     NOT NULL,
    created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS message_deliveries (
    message_id    TEXT NOT NULL,
    connection_id TEXT NOT NULL,
    delivered_at  DATETIME,
    PRIMARY KEY (message_id, connection_id),
    FOREIGN KEY (message_id) REFERENCES messages(id)
);

CREATE TABLE IF NOT EXISTS registry (
    id          TEXT     PRIMARY KEY,
    role        TEXT     NOT NULL,
    key         TEXT     NOT NULL,
    value       TEXT     NOT NULL,
    description TEXT     NOT NULL DEFAULT '',
    updated_at  DATETIME NOT NULL,
    UNIQUE(role, key)
);
`

// Store wraps a SQLite database with a mutex protecting all write operations.
type Store struct {
	db *sql.DB
	mu sync.Mutex
}

// New opens (or creates) the SQLite database at path, enables WAL mode,
// and runs the schema migrations.
func New(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// DB returns the underlying *sql.DB. Intended for test access only.
func (s *Store) DB() *sql.DB {
	return s.db
}
