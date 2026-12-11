package bus

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"blue-bus/store"
)

// handleJoin creates a new session for the given role and returns its token.
func (s *Server) handleJoin(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	role, ok := req.GetArguments()["role"].(string)
	if !ok || role == "" {
		return mcp.NewToolResultError("role is required"), nil
	}

	sess := s.sess.Add(role)

	payload, err := json.Marshal(map[string]string{"token": sess.Token})
	if err != nil {
		return nil, fmt.Errorf("handleJoin: marshal: %w", err)
	}

	return mcp.NewToolResultText(string(payload)), nil
}

// handleSend validates the caller's session, inserts a message, and records
// delivery rows for all target connections (fan-out to a role or broadcast).
func (s *Server) handleSend(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	token := tokenFromRequest(ctx)
	sess, ok := s.sess.Get(token)
	if !ok || token == "" {
		return mcp.NewToolResultError("send: missing or invalid token"), nil
	}

	args := req.GetArguments()

	to, ok := args["to"].(string)
	if !ok || to == "" {
		return mcp.NewToolResultError("send: 'to' is required"), nil
	}

	message, ok := args["message"].(string)
	if !ok || message == "" {
		return mcp.NewToolResultError("send: 'message' is required"), nil
	}

	threadID, _ := args["thread_id"].(string)

	// Generate a random message ID.
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("handleSend: rand: %w", err)
	}
	messageID := hex.EncodeToString(b)

	msg := store.Message{
		ID:        messageID,
		ThreadID:  threadID,
		FromRole:  sess.Role,
		ToRole:    to,
		Body:      message,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.db.InsertMessage(msg); err != nil {
		return nil, fmt.Errorf("handleSend: InsertMessage: %w", err)
	}

	var connIDs []string
	if to == "*" {
		connIDs = s.sess.ConnectionIDsAll()
	} else {
		connIDs = s.sess.ConnectionIDs(to)
	}

	if err := s.db.RecordDeliveries(messageID, connIDs); err != nil {
		return nil, fmt.Errorf("handleSend: RecordDeliveries: %w", err)
	}

	payload, err := json.Marshal(map[string]string{"message_id": messageID})
	if err != nil {
		return nil, fmt.Errorf("handleSend: marshal: %w", err)
	}

	return mcp.NewToolResultText(string(payload)), nil
}

// handleRecv returns all undelivered messages for the caller's connection,
// optionally filtered by thread_id, and marks each as delivered.
func (s *Server) handleRecv(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	token := tokenFromRequest(ctx)
	sess, ok := s.sess.Get(token)
	if !ok || token == "" {
		return mcp.NewToolResultError("recv: missing or invalid token"), nil
	}

	args := req.GetArguments()
	threadID, _ := args["thread_id"].(string)

	msgs, err := s.db.GetUndelivered(sess.ConnectionID, threadID)
	if err != nil {
		return nil, fmt.Errorf("handleRecv: GetUndelivered: %w", err)
	}

	for _, msg := range msgs {
		if err := s.db.MarkDelivered(msg.ID, sess.ConnectionID); err != nil {
			return nil, fmt.Errorf("handleRecv: MarkDelivered %s: %w", msg.ID, err)
		}
	}

	type msgOut struct {
		ID        string `json:"id"`
		ThreadID  string `json:"thread_id"`
		FromRole  string `json:"from_role"`
		ToRole    string `json:"to_role"`
		Body      string `json:"body"`
		CreatedAt string `json:"created_at"`
	}

	out := make([]msgOut, len(msgs))
	for i, m := range msgs {
		out[i] = msgOut{
			ID:        m.ID,
			ThreadID:  m.ThreadID,
			FromRole:  m.FromRole,
			ToRole:    m.ToRole,
			Body:      m.Body,
			CreatedAt: m.CreatedAt.Format(time.RFC3339),
		}
	}

	payload, err := json.Marshal(map[string]any{"messages": out})
	if err != nil {
		return nil, fmt.Errorf("handleRecv: marshal: %w", err)
	}

	return mcp.NewToolResultText(string(payload)), nil
}

// handlePublish validates the caller's session and upserts a key-value entry
// into the registry under the caller's role.
func (s *Server) handlePublish(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	token := tokenFromRequest(ctx)
	sess, ok := s.sess.Get(token)
	if !ok || token == "" {
		return mcp.NewToolResultError("publish: missing or invalid token"), nil
	}

	args := req.GetArguments()

	key, ok := args["key"].(string)
	if !ok || key == "" {
		return mcp.NewToolResultError("publish: 'key' is required"), nil
	}

	value, ok := args["value"].(string)
	if !ok || value == "" {
		return mcp.NewToolResultError("publish: 'value' is required"), nil
	}

	description, _ := args["description"].(string)

	if err := s.db.UpsertEntry(store.Entry{
		Role:        sess.Role,
		Key:         key,
		Value:       value,
		Description: description,
		UpdatedAt:   time.Now().UTC(),
	}); err != nil {
		return nil, fmt.Errorf("handlePublish: UpsertEntry: %w", err)
	}

	payload, err := json.Marshal(map[string]bool{"ok": true})
	if err != nil {
		return nil, fmt.Errorf("handlePublish: marshal: %w", err)
	}

	return mcp.NewToolResultText(string(payload)), nil
}

// handleLookup returns registry entries optionally filtered by role and key.
// No token is required.
func (s *Server) handleLookup(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := req.GetArguments()
	role, _ := args["role"].(string)
	key, _ := args["key"].(string)

	entries, err := s.db.LookupEntries(role, key)
	if err != nil {
		return nil, fmt.Errorf("handleLookup: LookupEntries: %w", err)
	}

	type entryOut struct {
		Role        string `json:"role"`
		Key         string `json:"key"`
		Value       string `json:"value"`
		Description string `json:"description"`
		UpdatedAt   string `json:"updated_at"`
	}

	out := make([]entryOut, len(entries))
	for i, e := range entries {
		out[i] = entryOut{
			Role:        e.Role,
			Key:         e.Key,
			Value:       e.Value,
			Description: e.Description,
			UpdatedAt:   e.UpdatedAt.Format(time.RFC3339),
		}
	}

	payload, err := json.Marshal(map[string]any{"entries": out})
	if err != nil {
		return nil, fmt.Errorf("handleLookup: marshal: %w", err)
	}

	return mcp.NewToolResultText(string(payload)), nil
}
