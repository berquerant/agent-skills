package feature

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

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
	) (res *mcp.CallToolResult, out Out, err error) {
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
				var zero Out
				res = nil
				out = zero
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
			var zero Out
			return nil, zero, err
		}

		if raw, mErr := json.Marshal(out); mErr == nil && len(raw) > maxBytes {
			return buildTruncatedResult[Out](len(raw), maxBytes)
		}

		return nil, out, nil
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
	if tool.OutputSchema == nil {
		if schema, err := inferNormalizedSchema[Out](true); err == nil && schema != nil {
			tool.OutputSchema = schema
		}
	}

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
		slog.Any("input", guard.SanitizeForLog(ev.in)),
		slog.Any("output", guard.SanitizeForLog(ev.out)),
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
