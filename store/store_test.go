package store_test

import (
	"testing"

	"blue-bus/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_SetsWALAndCreatesSchema(t *testing.T) {
	s, err := store.New(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	var mode string
	row := s.DB().QueryRow("PRAGMA journal_mode")
	require.NoError(t, row.Scan(&mode))
	assert.Equal(t, "wal", mode)

	for _, table := range []string{"agents", "messages", "message_deliveries", "registry"} {
		var name string
		err := s.DB().QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?", table,
		).Scan(&name)
		assert.NoError(t, err, "table %s must exist", table)
	}
}
