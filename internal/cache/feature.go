package cache

import (
	"context"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// getOutputEnvelopeAllowanceBytes reserves 16 KiB headroom for JSON envelope metadata around
// cached payloads so entries at MaxCacheSize are not truncated during serialization.
const getOutputEnvelopeAllowanceBytes = 16 * 1024

// Feature implements feature.Feature for the cache module.
type Feature struct {
	cfg Config
	svc *Service
}

// NewFeature creates a cache Feature.
func NewFeature() *Feature {
	return &Feature{}
}

// NewFeatureWithConfig creates a cache Feature with explicit configuration.
func NewFeatureWithConfig(cfg Config) *Feature {
	return &Feature{cfg: cfg}
}

// Name returns the canonical feature name ("cache").
func (f *Feature) Name() string {
	return "cache"
}

// Tools returns the 7 cache tool names.
func (f *Feature) Tools() []string {
	return []string{
		"cache_get",
		"cache_search",
		"cache_set",
		"cache_exist",
		"cache_delete",
		"cache_version",
		"cache_purge",
	}
}

// Register initializes the cache service and registers the 7 cache MCP tools on s.
func (f *Feature) Register(s *mcp.Server, env feature.Env) error {
	cfg := f.cfg
	if cfg.Dir == "" {
		cfg.Dir = env.CacheDir
	}
	if cfg.MaxTTL <= 0 {
		cfg.MaxTTL = env.CacheMaxTTL
	}
	if cfg.MaxCacheSize <= 0 {
		cfg.MaxCacheSize = env.CacheMaxEntrySize
	}
	if cfg.MaxTotalCompressedCacheSize <= 0 {
		cfg.MaxTotalCompressedCacheSize = env.CacheMaxTotalSize
	}
	if cfg.Clock == nil {
		cfg.Clock = env.Clock
	}
	svc, err := NewService(cfg)
	if err != nil {
		return err
	}
	f.svc = svc

	getMaxBytes := max(int(cfg.MaxCacheSize)+getOutputEnvelopeAllowanceBytes, env.MaxOutputSize)

	feature.AddSafeToolWithMax(s, feature.SafeToolOptions{
		Env:      env,
		MaxBytes: getMaxBytes,
		Tool: &mcp.Tool{
			Name:        "cache_get",
			Description: "Retrieve cached execution record by key or invocation parameters (type, name, dir, args, stdin).",
			Annotations: feature.ReadOnlyAnnotations(),
		},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in QueryInput) (GetOutput, error) {
		return svc.Get(in), nil
	})

	feature.AddSafeTool(s, env, &mcp.Tool{
		Name:        "cache_search",
		Description: "Search or slice cached stdout/stderr by RE2 regex pattern or line range without returning the full payload.",
		Annotations: feature.ReadOnlyAnnotations(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in SearchInput) (SearchOutput, error) {
		return svc.Search(in), nil
	})

	feature.AddSafeTool(s, env, &mcp.Tool{
		Name:        "cache_set",
		Description: "Store raw upstream command or MCP tool execution output (before local filtering pipes like grep/jq) as a new immutable cache version.",
		Annotations: feature.WriteAnnotations(false),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in SetInput) (SetOutput, error) {
		return svc.Set(in), nil
	})

	feature.AddSafeTool(s, env, &mcp.Tool{
		Name:        "cache_exist",
		Description: "Check whether a valid (unexpired) cache entry exists without decompressing contents.",
		Annotations: feature.ReadOnlyAnnotations(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in QueryInput) (ExistOutput, error) {
		return svc.Exist(in), nil
	})

	feature.AddSafeTool(s, env, &mcp.Tool{
		Name:        "cache_delete",
		Description: "Delete cache entries for a key (all versions, 'latest', or a specific version).",
		Annotations: feature.DestructiveAnnotations(true),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in QueryInput) (DeleteOutput, error) {
		return svc.Delete(in), nil
	})

	feature.AddSafeTool(s, env, &mcp.Tool{
		Name:        "cache_version",
		Description: "List all existing, non-expired versions for a cache key without decompressing contents.",
		Annotations: feature.ReadOnlyAnnotations(),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in VersionInput) (VersionOutput, error) {
		return svc.Version(in), nil
	})

	feature.AddSafeTool(s, env, &mcp.Tool{
		Name:        "cache_purge",
		Description: "Purge cache files across all shard subdirectories (expired only by default, or all when all=true).",
		Annotations: feature.DestructiveAnnotations(true),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in PurgeInput) (PurgeOutput, error) {
		return svc.Purge(in), nil
	})

	return nil
}

// Close releases underlying storage resources.
func (f *Feature) Close() error {
	if f.svc != nil {
		return f.svc.Close()
	}
	return nil
}
