package sessions

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// Session represents an active session with a unique token and connection ID.
type Session struct {
	Token        string
	Role         string
	ConnectionID string
}

// Store holds active sessions in memory, protected by a read-write mutex.
type Store struct {
	mu    sync.RWMutex
	tokens map[string]*Session           // token -> session
	roles  map[string][]*Session         // role -> list of sessions
}

// New creates a new in-memory session store.
func New() *Store {
	return &Store{
		tokens: make(map[string]*Session),
		roles:  make(map[string][]*Session),
	}
}

// Add creates a new session with the given role, generating unique Token and ConnectionID.
// Both are 32-character hex strings (16 bytes of crypto/rand).
func (s *Store) Add(role string) *Session {
	token := randomHex()
	connID := randomHex()

	sess := &Session{
		Token:        token,
		Role:         role,
		ConnectionID: connID,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.tokens[token] = sess
	s.roles[role] = append(s.roles[role], sess)

	return sess
}

// Get retrieves a session by token. Returns (nil, false) if not found.
func (s *Store) Get(token string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sess, ok := s.tokens[token]
	return sess, ok
}

// Remove deletes a session from both the tokens and roles maps.
func (s *Store) Remove(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, ok := s.tokens[token]
	if !ok {
		return
	}

	delete(s.tokens, token)

	// Remove from roles map
	if roleSessions, ok := s.roles[sess.Role]; ok {
		for i, roleSess := range roleSessions {
			if roleSess.Token == token {
				s.roles[sess.Role] = append(roleSessions[:i], roleSessions[i+1:]...)
				break
			}
		}
		// Clean up empty role entries
		if len(s.roles[sess.Role]) == 0 {
			delete(s.roles, sess.Role)
		}
	}
}

// ConnectionIDs returns all active connection IDs for a given role.
func (s *Store) ConnectionIDs(role string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions, ok := s.roles[role]
	if !ok {
		return []string{}
	}

	ids := make([]string, len(sessions))
	for i, sess := range sessions {
		ids[i] = sess.ConnectionID
	}
	return ids
}

// ConnectionIDsAll returns all active connection IDs across all roles.
// Iterates the tokens map to avoid double-counting.
func (s *Store) ConnectionIDsAll() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]string, 0, len(s.tokens))
	for _, sess := range s.tokens {
		ids = append(ids, sess.ConnectionID)
	}
	return ids
}

// randomHex generates a random 32-character hex string (16 bytes).
func randomHex() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
