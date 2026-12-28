package feature

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SafeToolOptions configures environment, metadata, and output size bounds for AddSafeToolWithMax.
type SafeToolOptions struct {
	Env      Env
	MaxBytes int // Output cap in bytes; when <= 0 falls back to Env.MaxOutputSize then DefaultMaxOutputBytes.
	Tool     *mcp.Tool
}

// AddSafeTool registers a typed MCP tool with automatic panic recovery, server-wide tool call logging,
// and output size bounding using env.MaxOutputSize.
// Callers should populate tool.Annotations using ReadOnlyAnnotations, WriteAnnotations, or DestructiveAnnotations.
func AddSafeTool[In, Out any](
	s *mcp.Server,
	env Env,
	tool *mcp.Tool,
	handler func(ctx context.Context, req *mcp.CallToolRequest, in In) (Out, error),
) {
	AddSafeToolWithMax(s, SafeToolOptions{
		Env:      env,
		MaxBytes: env.MaxOutputSize,
		Tool:     tool,
	}, handler)
}

// AddSafeToolWithMax registers a typed MCP tool with automatic panic recovery, server-wide tool call
// logging via opts.Env.Logger, and a custom maximum output size limit in bytes.
// Callers should populate opts.Tool.Annotations using ReadOnlyAnnotations, WriteAnnotations, or DestructiveAnnotations.
func AddSafeToolWithMax[In, Out any](
	s *mcp.Server,
	opts SafeToolOptions,
	handler func(ctx context.Context, req *mcp.CallToolRequest, in In) (Out, error),
) {
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = opts.Env.MaxOutputSize
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxOutputBytes
	}

	wrapper := func(
		ctx context.Context,
		req *mcp.CallToolRequest,
		in In,
	) (res *mcp.CallToolResult, outAny any, err error) {
		var out Out
		start := time.Now()
		defer func() {
			durationMS := time.Since(start).Milliseconds()
			if rec := recover(); rec != nil {
				safePanic := guard.RedactSecretsInString(fmt.Sprint(rec))
				if opts.Env.Logger != nil {
					opts.Env.Logger.Error("tool handler panicked",
						slog.String("tool", opts.Tool.Name),
						slog.Int64("duration_ms", durationMS),
						slog.String("panic", safePanic),
					)
				}
				res = nil
				outAny = nil
				err = fmt.Errorf("internal panic in tool %s: %s", opts.Tool.Name, safePanic)
				return
			}
			logToolCall(ctx, toolCallLog[In, Out]{
				logger:     opts.Env.Logger,
				toolName:   opts.Tool.Name,
				durationMS: durationMS,
				in:         in,
				out:        out,
				res:        res,
				err:        err,
			})
		}()

		out, err = handler(ctx, req, in)
		if err != nil {
			return nil, nil, err
		}

		raw, mErr := json.Marshal(out)
		if mErr != nil {
			return nil, nil, fmt.Errorf("marshal output for tool %s: %w", opts.Tool.Name, mErr)
		}
		if len(raw) > maxBytes {
			tRes, _, tErr := buildTruncatedResult[Out](len(raw), maxBytes)
			return tRes, nil, tErr
		}

		// Emit JSON once via TextContent (no StructuredContent duplication).
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(raw)}},
		}, nil, nil
	}

	if opts.Tool == nil {
		panic("feature.AddSafeToolWithMax: opts.Tool must not be nil")
	}
	tool := *opts.Tool
	if tool.InputSchema == nil {
		if schema, err := inferNormalizedSchema[In](false); err == nil && schema != nil {
			tool.InputSchema = schema
		}
	}
	// Intentionally omit wire OutputSchema (registering Out as any with mcp.AddTool)
	// to cut tools/list Layer 0 token overhead by ~50% while retaining Go Out type safety above.
	tool.OutputSchema = nil

	mcp.AddTool(s, &tool, wrapper)
}

type toolCallLog[In, Out any] struct {
	logger     *slog.Logger
	toolName   string
	durationMS int64
	in         In
	out        Out
	res        *mcp.CallToolResult
	err        error
}

// maxDebugPayloadBytes caps debug-logged sanitized payloads so large outputs (e.g. cache_get)
// do not incur full JSON re-marshaling and secret regex scans when --log-level=debug is active.
// debugRedactOverlapBytes extends the scanned prefix so tokens straddling the boundary are still redacted.
const (
	maxDebugPayloadBytes    = 4096
	debugRedactOverlapBytes = 256
)

func sanitizeDebugPayload(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		return guard.SanitizeForLog(v)
	}
	if len(raw) > maxDebugPayloadBytes {
		scanEnd := min(len(raw), maxDebugPayloadBytes+debugRedactOverlapBytes)
		redacted := guard.RedactSecretsInString(string(raw[:scanEnd]))
		preview := truncateUTF8(redacted, maxDebugPayloadBytes)
		return fmt.Sprintf("<truncated %d bytes: %s...>", len(raw), preview)
	}
	return guard.SanitizeForLog(v)
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}

func logToolCall[In, Out any](ctx context.Context, ev toolCallLog[In, Out]) {
	if ev.logger == nil {
		return
	}
	isErr := ev.err != nil || (ev.res != nil && ev.res.IsError)
	ev.logger.InfoContext(ctx, "tool call",
		slog.String("tool", ev.toolName),
		slog.Int64("duration_ms", ev.durationMS),
		slog.Bool("is_error", isErr),
	)
	if !ev.logger.Enabled(ctx, slog.LevelDebug) {
		return
	}
	var errText any
	if ev.err != nil {
		errText = guard.RedactSecretsInString(ev.err.Error())
	}
	ev.logger.DebugContext(ctx, "tool call payload",
		slog.String("tool", ev.toolName),
		slog.Any("input", sanitizeDebugPayload(ev.in)),
		slog.Any("output", sanitizeDebugPayload(ev.out)),
		slog.Any("error", errText),
	)
}

func buildTruncatedResult[Out any](sizeBytes, maxBytes int) (*mcp.CallToolResult, Out, error) {
	truncated := map[string]any{
		"ok":         false,
		"truncated":  true,
		"size_bytes": sizeBytes,
		"max_bytes":  maxBytes,
		"error": map[string]any{
			"code":    "output_too_large",
			"message": fmt.Sprintf("serialized output (%d bytes) exceeds limit (%d bytes)", sizeBytes, maxBytes),
		},
	}
	b, _ := json.Marshal(truncated)
	var zero Out
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(b)},
		},
	}, zero, nil
}
