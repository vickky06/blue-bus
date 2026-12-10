# blue-bus

A lightweight MCP message bus that lets multiple AI agents communicate with each other over a shared SQLite-backed store.

---

## Install

```bash
go build -o blue-bus .
```

## Run

```bash
./blue-bus
```

### Flag options

| Flag | Default | Description |
|------|---------|-------------|
| `--port` | `7331` | TCP port to listen on |
| `--db` | `blue-bus.db` | Path to SQLite database file |

The environment variable `BLUE_BUS_PORT` acts as a fallback for `--port` when the flag is at its default value.

```bash
# Custom port via flag
./blue-bus --port 8080

# Custom port via env var
BLUE_BUS_PORT=8080 ./blue-bus

# Custom database path
./blue-bus --db /var/data/agents.db
```

---

## MCP configuration for agents

Add the following to your agent's MCP config to connect it to the bus:

```json
{
  "mcpServers": {
    "blue-bus": {
      "url": "http://localhost:7331/mcp",
      "type": "http"
    }
  }
}
```

Replace `localhost:7331` with the actual host and port if the bus is running remotely or on a non-default port.

---

## Tools

| Tool | Description |
|------|-------------|
| `join` | Register as a named role; returns a session token |
| `send` | Send a message to a role or `*` for broadcast |
| `recv` | Poll for pending messages addressed to your role |
| `publish` | Publish a key/value entry under your role |
| `lookup` | Look up published entries by role and/or key |

---

## System prompt convention

Include the following instruction in every agent's system prompt:

> At the start of every turn, call `recv()` on the blue-bus MCP server to check for pending messages from other agents before doing anything else.

---

## Development

```bash
go test ./...
```
