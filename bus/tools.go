package bus

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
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

// handleSend is a stub — not yet implemented.
func (s *Server) handleSend(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError("send: not implemented"), nil
}

// handleRecv is a stub — not yet implemented.
func (s *Server) handleRecv(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError("recv: not implemented"), nil
}

// handlePublish is a stub — not yet implemented.
func (s *Server) handlePublish(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError("publish: not implemented"), nil
}

// handleLookup is a stub — not yet implemented.
func (s *Server) handleLookup(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError("lookup: not implemented"), nil
}
