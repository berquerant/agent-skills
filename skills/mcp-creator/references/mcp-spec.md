# MCP Specification Reference

> [!NOTE] Local Reference Snapshot (MCP 2026-07-28, verified 2026-12)
> This document is a local, self-contained summary of the Model Context Protocol (MCP) specification (`2026-07-28`).
> Originally derived from: `https://modelcontextprotocol.io/specification` (for human citation only).
> **AI agents rely strictly on this local specification and do not fetch or access external URLs autonomously.**

---

## Architecture Overview

```
MCP Host (AI app, e.g. Claude)
  └── MCP Client  ──(dedicated connection)──  MCP Server
```

- **MCP Host**: AI application that manages one or more MCP clients.
- **MCP Client**: One per server. Maintains the connection, obtains context.
- **MCP Server**: Program that exposes tools, resources, and/or prompts.

---

## Transport Options

| Transport       | Use case               | Auth                          |
|-----------------|------------------------|-------------------------------|
| **stdio**       | Local, single-client   | None (process trust)          |
| **Streamable HTTP** | Remote, multi-client | Bearer token / OAuth (recommended) |

> For STDIO servers: **never write to stdout**. Use stderr for logs.
> Python: `logging.getLogger(__name__)` → writes to stderr.
> TypeScript: use `console.error()`.

---

## Primitives

### Tools — Model-controlled actions

Defined with a `name`, `description`, and `inputSchema` (JSON Schema).
The LLM decides when and how to call tools based on user intent.

```typescript
{
  name: "searchFlights",
  description: "Search for available flights",
  inputSchema: {
    type: "object",
    properties: {
      origin:      { type: "string" },
      destination: { type: "string" },
      date:        { type: "string", format: "date" }
    },
    required: ["origin", "destination", "date"]
  }
}
```

Protocol methods: `tools/list`, `tools/call`

### Resources — Application-controlled context (read-only)

Identified by URIs. Provide passive data for context (files, DB schemas, etc.).

Protocol methods: `resources/list`, `resources/read`

### Prompts — User-controlled templates

Pre-built instruction templates that guide the model. Surfaced in the host UI
for users to select.

Protocol methods: `prompts/list`, `prompts/get`

---

## Protocol Basics

- Based on **JSON-RPC 2.0**.
- **Stateless (`2026-07-28`)**: Protocol-level sessions and the legacy `initialize` handshake are removed; every request carries `_meta` with protocol version and client capabilities for horizontal scaling over Streamable HTTP.
- **Discovery**: Clients send mandatory `server/discover` to learn what the server supports. Responses are cacheable (`ttlMs`).
- **Notifications**: Opt-in change events via `subscriptions/listen` (e.g., `notifications/tools/list_changed`).
- **Extensions & Tasks**: Asynchronous long-running **Tasks** live outside the stateless core inside the official extension framework.
- **Elicitation (Dynamic User Interaction)**:
  - **Form Mode**: Requests structured non-sensitive inputs validated by JSON Schema.
  - **URL Mode**: Out-of-band browser interaction; required for sensitive data (passwords, API tokens, OAuth flows, payment credentials) so secrets bypass the MCP client.

---

## Python SDK Quick Reference (mcp 2.0+)

For a complete runnable server example, see
[server_mcp.py](../examples/server_mcp.py).

```python
from mcp.server import MCPServer

mcp = MCPServer("my-server")

@mcp.tool()
async def my_tool(x: int, y: int) -> int:
    """Add two numbers."""
    return x + y

if __name__ == "__main__":
    mcp.run()
```

> Note: In legacy MCP Python SDK v1 (`mcp<2.0.0`), the high-level server class was imported via `from mcp.server.fastmcp import FastMCP`. In `mcp>=2.0.0`, use `from mcp.server import MCPServer`.

Dev/inspection:
```bash
uv run mcp dev server.py
```

> Python SDK v2.x requires **Python 3.11+**.

---

## TypeScript SDK v2 Quick Reference (`@modelcontextprotocol/server`)

SDK v2 implements the `2026-07-28` specification with split packages (`@modelcontextprotocol/server` and `@modelcontextprotocol/client`) and Standard Schema support (e.g., Zod v4). Legacy monolithic `@modelcontextprotocol/sdk` (`v1.x`) targets the `2025-11-25` revision in maintenance mode only.

```typescript
import { McpServer } from "@modelcontextprotocol/server";
import { StdioServerTransport } from "@modelcontextprotocol/server/stdio";
import { z } from "zod";

const server = new McpServer({ name: "my-server", version: "1.0.0" });

server.registerTool(
  "add",
  {
    description: "Add two numbers.",
    inputSchema: { x: z.number(), y: z.number() },
  },
  async ({ x, y }) => ({
    content: [{ type: "text", text: String(x + y) }],
  }),
);

async function main() {
  await server.connect(new StdioServerTransport());
  console.error("MCP server running on stdio");
}
main().catch((err) => {
  console.error(err);
  process.exit(1);
});
```

---

## Host Configuration
 
Most MCP hosts use a standardized JSON format to launch STDIO servers:

```json
{
  "mcpServers": {
    "my-server": {
      "command": "uv",
      "args": ["run", "--directory", "/path/to/project", "python", "server.py"]
    }
  }
}
```

### Typical Host Configuration Paths
- **Claude for Desktop**: `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS) / `%APPDATA%\Claude\claude_desktop_config.json` (Windows)
- **Antigravity CLI**: `.agents/mcp.json` (workspace) or global configuration
- **VS Code / Cursor / Codex / Other IDEs**: Project workspace `.vscode/mcp.json`, `.cursor/mcp.json`, or relevant client settings


---

## Implementation Guidance

For building MCP servers, rely on the protocol schemas, tool/resource definitions, and configuration examples documented in this reference.

