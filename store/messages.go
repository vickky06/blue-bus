package store

import (
	"database/sql"
	"time"
)

// Message represents a single bus message stored in the database.
type Message struct {
	ID        string
	ThreadID  string
	FromRole  string
	ToRole    string
	Body      string
	CreatedAt time.Time
}

// InsertMessage inserts msg into the messages table.
// It holds the store mutex for the duration of the write.
func (s *Store) InsertMessage(msg Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(
		`INSERT INTO messages (id, thread_id, from_role, to_role, body, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		msg.ID, msg.ThreadID, msg.FromRole, msg.ToRole, msg.Body, msg.CreatedAt,
	)
	return err
}

// RecordDeliveries inserts one row per connectionID into message_deliveries,
// linking them to messageID. Duplicate (message_id, connection_id) pairs are
// silently skipped via INSERT OR IGNORE. All inserts run inside a single
// transaction so a partial broadcast is never committed.
func (s *Store) RecordDeliveries(messageID string, connectionIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	for _, connID := range connectionIDs {
		_, err := tx.Exec(
			`INSERT OR IGNORE INTO message_deliveries (message_id, connection_id)
			 VALUES (?, ?)`,
			messageID, connID,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetUndelivered returns all messages that have a delivery record for
// connectionID where delivered_at is NULL (i.e. not yet delivered).
// When threadID is non-empty, results are further filtered to that thread.
// Returns an empty (non-nil) slice — never an error — when no rows match.
func (s *Store) GetUndelivered(connectionID, threadID string) ([]Message, error) {
	query := `
		SELECT m.id, m.thread_id, m.from_role, m.to_role, m.body, m.created_at
		FROM messages m
		JOIN message_deliveries md
		  ON md.message_id = m.id
		WHERE md.connection_id = ?
		  AND md.delivered_at IS NULL`

	args := []any{connectionID}
	if threadID != "" {
		query += ` AND m.thread_id = ?`
		args = append(args, threadID)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return []Message{}, err
	}
	defer rows.Close()

	msgs := []Message{}
	for rows.Next() {
		var msg Message
		if err := rows.Scan(
			&msg.ID, &msg.ThreadID, &msg.FromRole, &msg.ToRole,
			&msg.Body, &msg.CreatedAt,
		); err != nil {
			return []Message{}, err
		}
		msgs = append(msgs, msg)
	}
	if err := rows.Err(); err != nil {
		return []Message{}, err
	}
	return msgs, nil
}

// MarkDelivered sets delivered_at to the current time for the
// (messageID, connectionID) row in message_deliveries.
// It holds the store mutex for the duration of the write.
func (s *Store) MarkDelivered(messageID, connectionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(
		`UPDATE message_deliveries
		 SET delivered_at = datetime('now')
		 WHERE message_id = ? AND connection_id = ?`,
		messageID, connectionID,
	)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	return nil
}

// GetAndMarkDelivered fetches all undelivered messages for connectionID and
// marks them delivered within a single transaction, preventing two concurrent
// recv calls from returning the same messages.
func (s *Store) GetAndMarkDelivered(connectionID, threadID string) ([]Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	query := `
		SELECT m.id, m.thread_id, m.from_role, m.to_role, m.body, m.created_at
		FROM messages m
		JOIN message_deliveries md
		  ON md.message_id = m.id
		WHERE md.connection_id = ?
		  AND md.delivered_at IS NULL`

	args := []any{connectionID}
	if threadID != "" {
		query += ` AND m.thread_id = ?`
		args = append(args, threadID)
	}

	rows, err := tx.Query(query, args...)
	if err != nil {
		return nil, err
	}

	msgs := []Message{}
	for rows.Next() {
		var msg Message
		if err := rows.Scan(
			&msg.ID, &msg.ThreadID, &msg.FromRole, &msg.ToRole,
			&msg.Body, &msg.CreatedAt,
		); err != nil {
			rows.Close()
			return nil, err
		}
		msgs = append(msgs, msg)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for _, msg := range msgs {
		_, err := tx.Exec(
			`UPDATE message_deliveries
			 SET delivered_at = datetime('now')
			 WHERE message_id = ? AND connection_id = ?`,
			msg.ID, connectionID,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return msgs, nil
}
