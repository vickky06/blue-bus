package sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdd_ReturnsUniqueTokens(t *testing.T) {
	s := New()
	a := s.Add("frontend")
	b := s.Add("frontend")
	assert.NotEqual(t, a.Token, b.Token)
	assert.NotEqual(t, a.ConnectionID, b.ConnectionID)
	assert.Equal(t, "frontend", a.Role)
}

func TestGet_FindsByToken(t *testing.T) {
	s := New()
	sess := s.Add("gateway")
	got, ok := s.Get(sess.Token)
	assert.True(t, ok)
	assert.Equal(t, sess.ConnectionID, got.ConnectionID)
}

func TestGet_MissingToken(t *testing.T) {
	s := New()
	_, ok := s.Get("not-a-token")
	assert.False(t, ok)
}

func TestConnectionIDs_ByRole(t *testing.T) {
	s := New()
	a := s.Add("gateway")
	b := s.Add("gateway")
	s.Add("frontend")
	ids := s.ConnectionIDs("gateway")
	assert.ElementsMatch(t, []string{a.ConnectionID, b.ConnectionID}, ids)
}

func TestConnectionIDsAll(t *testing.T) {
	s := New()
	a := s.Add("gateway")
	b := s.Add("frontend")
	ids := s.ConnectionIDsAll()
	assert.ElementsMatch(t, []string{a.ConnectionID, b.ConnectionID}, ids)
}

func TestRemove(t *testing.T) {
	s := New()
	sess := s.Add("replication")
	s.Remove(sess.Token)
	_, ok := s.Get(sess.Token)
	assert.False(t, ok)
	assert.Empty(t, s.ConnectionIDs("replication"))
}
