package store_test

import (
	"testing"
	"time"

	"blue-bus/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpsertAndLookup_ByRole(t *testing.T) {
	db := newTestDB(t)
	require.NoError(t, db.UpsertEntry(store.Entry{
		Role: "replication", Key: "error-codes", Value: `{"401":"unauthorized"}`, Description: "HTTP errors",
	}))
	entries, err := db.LookupEntries("replication", "")
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, `{"401":"unauthorized"}`, entries[0].Value)
}

func TestUpsert_UpdatesExistingKey(t *testing.T) {
	db := newTestDB(t)
	db.UpsertEntry(store.Entry{Role: "gateway", Key: "schema", Value: "v1"})
	db.UpsertEntry(store.Entry{Role: "gateway", Key: "schema", Value: "v2"})

	entries, _ := db.LookupEntries("gateway", "schema")
	require.Len(t, entries, 1)
	assert.Equal(t, "v2", entries[0].Value)
}

func TestLookup_AllRoles(t *testing.T) {
	db := newTestDB(t)
	db.UpsertEntry(store.Entry{Role: "frontend", Key: "contract", Value: "fe"})
	db.UpsertEntry(store.Entry{Role: "replication", Key: "contract", Value: "be"})

	entries, err := db.LookupEntries("", "contract")
	require.NoError(t, err)
	assert.Len(t, entries, 2)
}

func TestLookup_AllRolesAndKeys(t *testing.T) {
	db := newTestDB(t)
	db.UpsertEntry(store.Entry{Role: "frontend", Key: "contract", Value: "fe"})
	db.UpsertEntry(store.Entry{Role: "replication", Key: "config", Value: "be"})

	entries, err := db.LookupEntries("", "")
	require.NoError(t, err)
	assert.Len(t, entries, 2)
}

func TestLookup_SpecificRoleAndKey(t *testing.T) {
	db := newTestDB(t)
	db.UpsertEntry(store.Entry{Role: "frontend", Key: "contract", Value: "fe"})
	db.UpsertEntry(store.Entry{Role: "frontend", Key: "schema", Value: "schema-v1"})
	db.UpsertEntry(store.Entry{Role: "replication", Key: "contract", Value: "be"})

	entries, err := db.LookupEntries("frontend", "contract")
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "fe", entries[0].Value)
}

func TestEntry_UpdatedAtSet(t *testing.T) {
	db := newTestDB(t)
	now := time.Now()
	db.UpsertEntry(store.Entry{Role: "gateway", Key: "schema", Value: "v1"})

	entries, _ := db.LookupEntries("gateway", "schema")
	require.Len(t, entries, 1)
	assert.True(t, entries[0].UpdatedAt.After(now.Add(-1*time.Second)), "UpdatedAt should be set")
}

func TestLookup_EmptyReturnsNilSlice(t *testing.T) {
	db := newTestDB(t)
	entries, err := db.LookupEntries("nonexistent", "key")
	require.NoError(t, err)
	assert.Empty(t, entries)
}
