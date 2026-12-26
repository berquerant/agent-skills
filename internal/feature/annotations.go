package feature

import "github.com/modelcontextprotocol/go-sdk/mcp"

// ReadOnlyAnnotations returns ToolAnnotations for read-only, closed-world tools.
func ReadOnlyAnnotations() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		ReadOnlyHint:   true,
		IdempotentHint: true,
		OpenWorldHint:  new(false),
		// DestructiveHint is intentionally left nil because MCP defines it only when ReadOnlyHint is false.
	}
}

// WriteAnnotations returns ToolAnnotations for non-destructive, closed-world write tools.
func WriteAnnotations(idempotent bool) *mcp.ToolAnnotations {
	return writeAnnotations(false, idempotent)
}

// DestructiveAnnotations returns ToolAnnotations for destructive, closed-world write tools.
func DestructiveAnnotations(idempotent bool) *mcp.ToolAnnotations {
	return writeAnnotations(true, idempotent)
}

func writeAnnotations(destructive, idempotent bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		ReadOnlyHint:    false,
		DestructiveHint: new(destructive),
		IdempotentHint:  idempotent,
		OpenWorldHint:   new(false),
	}
}
