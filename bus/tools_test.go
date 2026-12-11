package bus_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"blue-bus/bus"
	"blue-bus/sessions"
	"blue-bus/store"
)

// newTestServer creates an httptest.Server backed by a fresh in-memory bus.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	// Create a temporary SQLite database.
	dir := t.TempDir()
	db, err := store.New(fmt.Sprintf("%s/test.db", dir))
	require.NoError(t, err, "store.New")
	t.Cleanup(func() { _ = db.Close() })

	sess := sessions.New()
	srv := bus.New(db, sess)

	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

// callToolRaw sends a JSON-RPC tools/call POST to the given URL and returns
// the parsed content of the first text result item. token may be empty.
func callToolRaw(t *testing.T, url string, name string, args map[string]any, token string) map[string]any {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      name,
			"arguments": args,
		},
	})
	require.NoError(t, err, "marshal tool call")

	req, err := http.NewRequest(http.MethodPost, url+"/mcp", bytes.NewReader(body))
	require.NoError(t, err, "build request")
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-Bus-Token", token)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err, "POST /mcp")
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode,
		"expected 200 from /mcp; check response body for details")

	// Decode the JSON-RPC envelope.
	var envelope struct {
		Result *struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
		Error *json.RawMessage `json:"error"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&envelope), "decode envelope")

	if envelope.Error != nil {
		t.Fatalf("tools/call %q returned JSON-RPC error: %s", name, *envelope.Error)
	}
	require.NotNil(t, envelope.Result, "tools/call %q: result is nil", name)
	require.False(t, envelope.Result.IsError,
		"tools/call %q: result.isError is true", name)
	require.NotEmpty(t, envelope.Result.Content,
		"tools/call %q: result.content is empty", name)

	text := envelope.Result.Content[0].Text

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(text), &out),
		"unmarshal tool result JSON: %q", text)
	return out
}

// callTool sends a JSON-RPC tools/call POST to ts and returns the parsed
// content of the first text result item. token may be empty.
func callTool(t *testing.T, ts *httptest.Server, name string, args map[string]any, token string) map[string]any {
	t.Helper()
	return callToolRaw(t, ts.URL, name, args, token)
}

// joinAs calls the join tool with the given role and returns the resulting token.
func joinAs(t *testing.T, ts *httptest.Server, role string) string {
	t.Helper()
	result := callTool(t, ts, "join", map[string]any{"role": role}, "")
	token, ok := result["token"].(string)
	require.True(t, ok, "join did not return a string token")
	require.NotEmpty(t, token, "join returned empty token")
	return token
}

func TestJoin_ReturnsToken(t *testing.T) {
	srv := newTestServer(t)
	result := callTool(t, srv, "join", map[string]any{"role": "frontend"}, "")
	token, ok := result["token"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, token)
}

func TestSendAndRecv_BasicDelivery(t *testing.T) {
	srv := newTestServer(t)
	senderToken := joinAs(t, srv, "replication")
	recvToken := joinAs(t, srv, "frontend")

	sendResult := callTool(t, srv, "send", map[string]any{
		"to": "frontend", "message": "contract updated",
	}, senderToken)
	assert.NotEmpty(t, sendResult["message_id"])

	recvResult := callTool(t, srv, "recv", map[string]any{}, recvToken)
	msgs := recvResult["messages"].([]any)
	require.Len(t, msgs, 1)
	assert.Equal(t, "contract updated", msgs[0].(map[string]any)["body"])
}

func TestRecv_EmptyOnFreshSession(t *testing.T) {
	srv := newTestServer(t)
	token := joinAs(t, srv, "gateway")
	result := callTool(t, srv, "recv", map[string]any{}, token)
	msgs := result["messages"].([]any)
	assert.Empty(t, msgs)
}

func TestRecv_NotDeliveredTwice(t *testing.T) {
	srv := newTestServer(t)
	sender := joinAs(t, srv, "replication")
	receiver := joinAs(t, srv, "frontend")
	callTool(t, srv, "send", map[string]any{"to": "frontend", "message": "once"}, sender)
	callTool(t, srv, "recv", map[string]any{}, receiver) // first recv marks delivered
	result := callTool(t, srv, "recv", map[string]any{}, receiver)
	assert.Empty(t, result["messages"].([]any))
}

func TestSend_Broadcast(t *testing.T) {
	srv := newTestServer(t)
	sender := joinAs(t, srv, "replication")
	r1 := joinAs(t, srv, "frontend")
	r2 := joinAs(t, srv, "gateway")
	callTool(t, srv, "send", map[string]any{"to": "*", "message": "broadcast"}, sender)
	assert.Len(t, callTool(t, srv, "recv", map[string]any{}, r1)["messages"].([]any), 1)
	assert.Len(t, callTool(t, srv, "recv", map[string]any{}, r2)["messages"].([]any), 1)
}

func TestRecv_ThreadIDFilter(t *testing.T) {
	srv := newTestServer(t)
	sender := joinAs(t, srv, "replication")
	receiver := joinAs(t, srv, "frontend")
	callTool(t, srv, "send", map[string]any{"to": "frontend", "message": "in-thread", "thread_id": "verify-mock"}, sender)
	callTool(t, srv, "send", map[string]any{"to": "frontend", "message": "other"}, sender)
	result := callTool(t, srv, "recv", map[string]any{"thread_id": "verify-mock"}, receiver)
	msgs := result["messages"].([]any)
	require.Len(t, msgs, 1)
	assert.Equal(t, "in-thread", msgs[0].(map[string]any)["body"])
}

func TestSend_LargePayload(t *testing.T) {
	srv := newTestServer(t)
	sender := joinAs(t, srv, "gateway")
	receiver := joinAs(t, srv, "replication")
	large := strings.Repeat("x", 100_000)
	callTool(t, srv, "send", map[string]any{"to": "replication", "message": large}, sender)
	result := callTool(t, srv, "recv", map[string]any{}, receiver)
	msgs := result["messages"].([]any)
	require.Len(t, msgs, 1)
	assert.Equal(t, 100_000, len(msgs[0].(map[string]any)["body"].(string)))
}

func TestPublishAndLookup_ByRole(t *testing.T) {
	srv := newTestServer(t)
	token := joinAs(t, srv, "replication")
	callTool(t, srv, "publish", map[string]any{
		"key": "error-codes", "value": `{"401":"unauthorized"}`, "description": "HTTP errors",
	}, token)
	result := callTool(t, srv, "lookup", map[string]any{"role": "replication"}, "")
	entries := result["entries"].([]any)
	require.Len(t, entries, 1)
	assert.Equal(t, `{"401":"unauthorized"}`, entries[0].(map[string]any)["value"])
}

func TestPublish_Upserts(t *testing.T) {
	srv := newTestServer(t)
	token := joinAs(t, srv, "gateway")
	callTool(t, srv, "publish", map[string]any{"key": "schema", "value": "v1"}, token)
	callTool(t, srv, "publish", map[string]any{"key": "schema", "value": "v2"}, token)
	result := callTool(t, srv, "lookup", map[string]any{"role": "gateway", "key": "schema"}, "")
	entries := result["entries"].([]any)
	require.Len(t, entries, 1)
	assert.Equal(t, "v2", entries[0].(map[string]any)["value"])
}

func TestLookup_NoFilter_ReturnsAll(t *testing.T) {
	srv := newTestServer(t)
	t1 := joinAs(t, srv, "frontend")
	t2 := joinAs(t, srv, "replication")
	callTool(t, srv, "publish", map[string]any{"key": "k", "value": "fe"}, t1)
	callTool(t, srv, "publish", map[string]any{"key": "k", "value": "be"}, t2)
	result := callTool(t, srv, "lookup", map[string]any{}, "")
	assert.Len(t, result["entries"].([]any), 2)
}

// newTestStoreOnly creates a store backed by a temporary SQLite DB without
// creating sessions or a bus.Server.  It is used by restart tests that need to
// share a store across two server instances.
func newTestStoreOnly(t *testing.T) *store.Store {
	t.Helper()
	dir := t.TempDir()
	db, err := store.New(fmt.Sprintf("%s/test.db", dir))
	require.NoError(t, err, "store.New")
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestRestart_NewSessionDoesNotReceiveOldMessages(t *testing.T) {
	db := newTestStoreOnly(t) // shared store, session store replaced below
	sess1 := sessions.New()
	srv1 := httptest.NewServer(bus.New(db, sess1).Handler())
	defer srv1.Close()

	senderToken := callToolRaw(t, srv1.URL, "join", map[string]any{"role": "replication"}, "")["token"].(string)
	// gateway joins session 1
	gwToken1 := callToolRaw(t, srv1.URL, "join", map[string]any{"role": "gateway"}, "")["token"].(string)
	// send while gateway is connected
	callToolRaw(t, srv1.URL, "send", map[string]any{"to": "gateway", "message": "pre-restart"}, senderToken)
	// gateway reads it
	r1 := callToolRaw(t, srv1.URL, "recv", map[string]any{}, gwToken1)
	assert.Len(t, r1["messages"].([]any), 1)

	// simulate server restart: new sessions store, same DB
	sess2 := sessions.New()
	srv2 := httptest.NewServer(bus.New(db, sess2).Handler())
	defer srv2.Close()

	// gateway re-joins with new session
	gwToken2 := callToolRaw(t, srv2.URL, "join", map[string]any{"role": "gateway"}, "")["token"].(string)
	// should NOT receive the old already-delivered message
	r2 := callToolRaw(t, srv2.URL, "recv", map[string]any{}, gwToken2)
	assert.Empty(t, r2["messages"].([]any))
}
