package store_test

import (
	"testing"
	"time"

	"blue-bus/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDB(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.New(t.TempDir() + "/test.db")
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func TestInsertAndGetUndelivered(t *testing.T) {
	db := newTestDB(t)
	msg := store.Message{
		ID: "m1", ThreadID: "t1", FromRole: "replication",
		ToRole: "frontend", Body: "hello", CreatedAt: time.Now(),
	}
	require.NoError(t, db.InsertMessage(msg))
	require.NoError(t, db.RecordDeliveries("m1", []string{"conn-a", "conn-b"}))

	msgs, err := db.GetUndelivered("conn-a", "")
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	assert.Equal(t, "m1", msgs[0].ID)
	assert.Equal(t, "hello", msgs[0].Body)
}

func TestGetUndelivered_EmptyReturnsNilSlice(t *testing.T) {
	db := newTestDB(t)
	msgs, err := db.GetUndelivered("conn-nobody", "")
	require.NoError(t, err) // must not error on empty
	assert.Empty(t, msgs)
}

func TestMarkDelivered_ExcludesFromSubsequentRecv(t *testing.T) {
	db := newTestDB(t)
	db.InsertMessage(store.Message{ID: "m2", ToRole: "gateway", Body: "x", CreatedAt: time.Now()})
	db.RecordDeliveries("m2", []string{"conn-c"})
	db.MarkDelivered("m2", "conn-c")

	msgs, err := db.GetUndelivered("conn-c", "")
	require.NoError(t, err)
	assert.Empty(t, msgs)
}

func TestGetUndelivered_ThreadIDFilter(t *testing.T) {
	db := newTestDB(t)
	db.InsertMessage(store.Message{ID: "m3", ThreadID: "thread-x", Body: "in-thread", CreatedAt: time.Now()})
	db.InsertMessage(store.Message{ID: "m4", ThreadID: "thread-y", Body: "other", CreatedAt: time.Now()})
	db.RecordDeliveries("m3", []string{"conn-d"})
	db.RecordDeliveries("m4", []string{"conn-d"})

	msgs, err := db.GetUndelivered("conn-d", "thread-x")
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	assert.Equal(t, "m3", msgs[0].ID)
}
