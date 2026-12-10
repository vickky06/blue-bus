package bus_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

// callTool sends a JSON-RPC tools/call POST to ts and returns the parsed
// content of the first text result item.  token may be empty.
func callTool(t *testing.T, ts *httptest.Server, name string, args map[string]any, token string) map[string]any {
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

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/mcp", bytes.NewReader(body))
	require.NoError(t, err, "build request")
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("X-Bus-Token", token)
	}

	resp, err := ts.Client().Do(req)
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

func TestJoin_ReturnsToken(t *testing.T) {
	srv := newTestServer(t)
	result := callTool(t, srv, "join", map[string]any{"role": "frontend"}, "")
	token, ok := result["token"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, token)
}
