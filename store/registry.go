package store

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

// Entry represents a single registry entry with role, key, value, and metadata.
type Entry struct {
	Role        string
	Key         string
	Value       string
	Description string
	UpdatedAt   time.Time
}

// UpsertEntry inserts or updates an entry in the registry table.
// The id column is set to "role/key". On conflict, it updates value,
// description, and updated_at. It holds the store mutex for the duration
// of the write.
func (s *Store) UpsertEntry(e Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	id := hex.EncodeToString(b)
	_, err := s.db.Exec(
		`INSERT INTO registry (id, role, key, value, description, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(role, key)
		 DO UPDATE SET value=excluded.value, description=excluded.description, updated_at=excluded.updated_at`,
		id, e.Role, e.Key, e.Value, e.Description, time.Now(),
	)
	return err
}

// LookupEntries returns all entries matching the given role and key.
// When role is empty, matches all roles; when key is empty, matches all keys.
// Returns an empty (non-nil) slice when no rows match.
func (s *Store) LookupEntries(role, key string) ([]Entry, error) {
	query := `SELECT role, key, value, description, updated_at FROM registry`
	var args []any
	var whereClauses []string

	if role != "" {
		whereClauses = append(whereClauses, "role = ?")
		args = append(args, role)
	}
	if key != "" {
		whereClauses = append(whereClauses, "key = ?")
		args = append(args, key)
	}

	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return []Entry{}, err
	}
	defer rows.Close()

	entries := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.Role, &e.Key, &e.Value, &e.Description, &e.UpdatedAt); err != nil {
			return []Entry{}, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return []Entry{}, err
	}
	return entries, nil
}
