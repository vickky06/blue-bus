// Package bus exposes the MCP server for blue-bus.
package bus

import (
	"context"
	"net/http"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"blue-bus/sessions"
	"blue-bus/store"
)

// busTokenKey is the context key used to store the X-Bus-Token value.
type busTokenKey struct{}

// Server holds the application-layer state shared by all MCP tool handlers.
type Server struct {
	db   *store.Store
	sess *sessions.Store
}

// New creates a Server that uses db for persistent storage and sess for
// in-memory session tracking.
func New(db *store.Store, sess *sessions.Store) *Server {
	return &Server{db: db, sess: sess}
}

// Handler builds and returns the MCP HTTP handler.
//
// It registers all five tool stubs (join, send, recv, publish, lookup) and
// configures a context-injection middleware that extracts the X-Bus-Token
// header and makes it available to handlers via tokenFromRequest.
func (s *Server) Handler() http.Handler {
	mcpServer := server.NewMCPServer(
		"blue-bus",
		"0.1.0",
		server.WithToolCapabilities(false),
	)

	// join — fully implemented
	mcpServer.AddTool(
		mcp.NewTool("join",
			mcp.WithDescription("Join the bus and obtain a session token"),
			mcp.WithString("role",
				mcp.Description("Agent role (e.g. frontend, backend)"),
				mcp.Required(),
			),
		),
		s.handleJoin,
	)

	// send
	mcpServer.AddTool(
		mcp.NewTool("send",
			mcp.WithDescription("Send a message to a role"),
			mcp.WithString("to", mcp.Description("Target role or * for broadcast"), mcp.Required()),
			mcp.WithString("message", mcp.Description("Message body"), mcp.Required()),
			mcp.WithString("thread_id", mcp.Description("Optional thread ID for scoped conversations")),
		),
		s.handleSend,
	)

	// recv
	mcpServer.AddTool(
		mcp.NewTool("recv",
			mcp.WithDescription("Receive pending messages"),
			mcp.WithString("thread_id", mcp.Description("Optional thread ID filter")),
		),
		s.handleRecv,
	)

	// publish — stub
	mcpServer.AddTool(
		mcp.NewTool("publish",
			mcp.WithDescription("Publish a key-value pair to the registry"),
			mcp.WithString("key", mcp.Description("Registry key"), mcp.Required()),
			mcp.WithString("value", mcp.Description("Registry value"), mcp.Required()),
		),
		s.handlePublish,
	)

	// lookup — stub
	mcpServer.AddTool(
		mcp.NewTool("lookup",
			mcp.WithDescription("Look up a value from the registry"),
			mcp.WithString("role", mcp.Description("Optional role filter")),
			mcp.WithString("key", mcp.Description("Optional registry key filter")),
		),
		s.handleLookup,
	)

	httpServer := server.NewStreamableHTTPServer(
		mcpServer,
		server.WithStateLess(true),
		server.WithHTTPContextFunc(func(ctx context.Context, r *http.Request) context.Context {
			token := r.Header.Get("X-Bus-Token")
			return context.WithValue(ctx, busTokenKey{}, token)
		}),
	)

	return httpServer
}

// tokenFromRequest extracts the X-Bus-Token value that was injected into the
// context by the HTTP middleware in Handler.  Returns an empty string when no
// token was supplied.
func tokenFromRequest(ctx context.Context) string {
	v, _ := ctx.Value(busTokenKey{}).(string)
	return v
}
