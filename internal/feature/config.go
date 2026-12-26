package feature

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/structconfig"
	"github.com/spf13/pflag"
)

// EnvPrefix is the prefix for all structconfig-managed environment variables.
const EnvPrefix = "AGENT_SKILLS_MCP_"

const (
	// Supported MCP server transport modes selected via --transport.
	TransportStdio = "stdio"
	TransportHTTP  = "http"

	// Default Streamable HTTP endpoint settings; loopback-only bind limits exposure by default.
	DefaultHTTPAddr = "127.0.0.1:7999"
	DefaultHTTPPath = "/mcp"
)

// FeatureNames lists all 7 features in canonical order.
var FeatureNames = []string{
	"cache",
	"task-dag",
	"snippet-analyzer",
	"snippet-manager",
	"checkpoint",
	"pace-guard",
	"worktree",
}

// Config holds the runtime configuration for agent-skills-mcp.
// Values are resolved in precedence order: default < environment variable (AGENT_SKILLS_MCP_*) < CLI flag,
// using github.com/berquerant/structconfig.
type Config struct {
	Cache           bool `name:"cache" default:"true" usage:"enable cache feature"`
	TaskDAG         bool `name:"task-dag" default:"true" usage:"enable task-dag feature"`
	SnippetAnalyzer bool `name:"snippet-analyzer" default:"true" usage:"enable snippet-analyzer feature"`
	SnippetManager  bool `name:"snippet-manager" default:"true" usage:"enable snippet-manager feature"`
	Checkpoint      bool `name:"checkpoint" default:"true" usage:"enable checkpoint feature"`
	PaceGuard       bool `name:"pace-guard" default:"true" usage:"enable pace-guard feature"`
	Worktree        bool `name:"worktree" default:"true" usage:"enable worktree feature"`

	StateDir       string `name:"state-dir" default:"" usage:"state directory (default: $XDG_STATE_HOME/agent-skills-mcp)"`
	CacheDir       string `name:"cache-dir" default:"" usage:"cache directory (default: $XDG_CACHE_HOME/agent-skills-mcp/cache)"`
	CheckpointRoot string `name:"checkpoint-root" default:"" usage:"checkpoint root directory (default: $XDG_CACHE_HOME/agent-skills-mcp/checkpoints)"`
	SnippetRoot    string `name:"snippet-root" default:"" usage:"snippet root directory (default: $XDG_STATE_HOME/agent-skills-mcp/snippets)"`

	// Default limits: 1 hour TTL, 10 MiB uncompressed entry, 500 MiB total compressed cache, 32 KiB tool output (matches DefaultMaxOutputBytes).
	CacheMaxTTL       int   `name:"cache-max-ttl" default:"3600" usage:"maximum allowed cache TTL in seconds"`
	CacheMaxEntrySize int64 `name:"cache-max-entry-size" default:"10485760" usage:"maximum uncompressed cache entry size in bytes"`
	CacheMaxTotalSize int64 `name:"cache-max-total-size" default:"524288000" usage:"maximum total compressed cache size in bytes"`

	MaxOutputSize int    `name:"max-output-size" default:"32768" usage:"maximum serialized tool output size in bytes"`
	LogLevel      string `name:"log-level" default:"warn" usage:"log level (debug, info, warn, error)"`
	LogFile       string `name:"log-file" default:"" usage:"optional log file path (default: stderr)"`

	// Streamable HTTP transport settings (used when --transport=http; always stateless).
	Transport string `name:"transport" default:"stdio" usage:"MCP transport mode (stdio, http)"`
	HTTPAddr  string `name:"http-addr" default:"127.0.0.1:7999" usage:"HTTP listen address when --transport=http"`
	HTTPPath  string `name:"http-path" default:"/mcp" usage:"HTTP endpoint path when --transport=http"`

	// Enabled maps each canonical feature name to its resolved boolean state.
	Enabled map[string]bool `name:"-"`
}

// SetFlags registers all Config fields as pflags on fs using structconfig.
func SetFlags(fs *pflag.FlagSet) error {
	sc := structconfig.New[Config](structconfig.WithEnvPrefix(EnvPrefix))
	return sc.SetFlags(fs)
}

// FlagUsages returns the formatted pflag usage string for Config flags.
func FlagUsages() string {
	fs := pflag.NewFlagSet("agent-skills-mcp", pflag.ContinueOnError)
	_ = SetFlags(fs)
	return strings.TrimRight(fs.FlagUsages(), "\n")
}

// ParseConfig parses flags from args and resolves environment variables and XDG defaults
// using github.com/berquerant/structconfig.
// Precedence: CLI flag > environment variable > default value.
func ParseConfig(args []string, homeDir string) (*Config, error) {
	if homeDir == "" {
		if h, err := os.UserHomeDir(); err == nil {
			homeDir = h
		}
	}

	fs := pflag.NewFlagSet("agent-skills-mcp", pflag.ContinueOnError)
	fs.Usage = func() {}
	sc := structconfig.New[Config](structconfig.WithEnvPrefix(EnvPrefix))
	merger := structconfig.NewMerger[Config]()

	cfg, err := structconfig.NewConfigWithMerge(
		sc,
		merger,
		fs,
		structconfig.WithEnvPrefix(EnvPrefix),
		structconfig.WithArguments(args),
	)
	if err != nil {
		return nil, err
	}

	// When a flag is explicitly passed on the CLI with a value equal to the default tag
	// (e.g. --task-dag=true when AGENT_SKILLS_MCP_TASK_DAG=false), structconfig.Merger
	// compares against the default tag and keeps left (env) unless we apply explicitly
	// changed flags from fs.Changed.
	var fromFlags Config
	if err := sc.FromFlags(&fromFlags, fs); err != nil {
		return nil, err
	}
	applyChangedFlags(cfg, &fromFlags, fs)

	if err := cfg.finalize(homeDir); err != nil {
		return nil, err
	}
	return cfg, nil
}

func applyChangedFlags(dst, fromFlags *Config, fs *pflag.FlagSet) {
	dstVal := reflect.ValueOf(dst).Elem()
	srcVal := reflect.ValueOf(fromFlags).Elem()
	typ := dstVal.Type()
	for i := range typ.NumField() {
		tag := typ.Field(i).Tag.Get("name")
		if tag == "" || tag == "-" {
			continue
		}
		if fs.Changed(tag) && dstVal.Field(i).CanSet() {
			dstVal.Field(i).Set(srcVal.Field(i))
		}
	}
}

func (c *Config) finalize(homeDir string) error {
	c.SyncEnabledMap()

	if c.CacheDir == "" || c.CheckpointRoot == "" {
		xdgCache, err := resolveXDGDir("XDG_CACHE_HOME", homeDir, ".cache")
		if err != nil {
			return err
		}
		if c.CacheDir == "" {
			c.CacheDir = filepath.Join(xdgCache, "agent-skills-mcp", "cache")
		}
		if c.CheckpointRoot == "" {
			c.CheckpointRoot = filepath.Join(xdgCache, "agent-skills-mcp", "checkpoints")
		}
	}

	if c.StateDir == "" || c.SnippetRoot == "" {
		xdgState, err := resolveXDGDir("XDG_STATE_HOME", homeDir, filepath.Join(".local", "state"))
		if err != nil {
			return err
		}
		if c.StateDir == "" {
			c.StateDir = filepath.Join(xdgState, "agent-skills-mcp")
		}
		if c.SnippetRoot == "" {
			c.SnippetRoot = filepath.Join(xdgState, "agent-skills-mcp", "snippets")
		}
	}

	return c.validateLimits()
}

// SyncEnabledMap initializes Enabled from the canonical feature boolean fields when
// Enabled is nil, or refreshes the canonical feature entries if they are already present.
func (c *Config) SyncEnabledMap() {
	if c.Enabled == nil {
		c.Enabled = make(map[string]bool, len(FeatureNames))
	} else if _, hasStandard := c.Enabled["cache"]; !hasStandard {
		return
	}
	c.Enabled["cache"] = c.Cache
	c.Enabled["task-dag"] = c.TaskDAG
	c.Enabled["snippet-analyzer"] = c.SnippetAnalyzer
	c.Enabled["snippet-manager"] = c.SnippetManager
	c.Enabled["checkpoint"] = c.Checkpoint
	c.Enabled["pace-guard"] = c.PaceGuard
	c.Enabled["worktree"] = c.Worktree
}

func (c *Config) validateLimits() error {
	if c.CacheMaxTTL <= 0 {
		return fmt.Errorf("--cache-max-ttl must be > 0 (got %d)", c.CacheMaxTTL)
	}
	if c.CacheMaxEntrySize <= 0 {
		return fmt.Errorf("--cache-max-entry-size must be > 0 (got %d)", c.CacheMaxEntrySize)
	}
	if c.CacheMaxTotalSize <= 0 {
		return fmt.Errorf("--cache-max-total-size must be > 0 (got %d)", c.CacheMaxTotalSize)
	}
	if c.MaxOutputSize <= 0 {
		return fmt.Errorf("--max-output-size must be > 0 (got %d)", c.MaxOutputSize)
	}
	for _, p := range []string{c.StateDir, c.CacheDir, c.CheckpointRoot, c.SnippetRoot, c.LogFile} {
		if err := guard.CheckPathAllowed(p); err != nil {
			return err
		}
	}
	return c.validateTransport()
}

func (c *Config) validateTransport() error {
	mode := strings.ToLower(strings.TrimSpace(c.Transport))
	if mode == "" {
		mode = TransportStdio
	}
	if mode != TransportStdio && mode != TransportHTTP {
		return fmt.Errorf("invalid --transport %q (expected stdio, http)", c.Transport)
	}
	c.Transport = mode

	if mode != TransportHTTP {
		return nil
	}
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return fmt.Errorf("--http-addr must not be empty when --transport=http")
	}
	if !strings.HasPrefix(c.HTTPPath, "/") {
		return fmt.Errorf("--http-path must start with '/' (got %q)", c.HTTPPath)
	}
	if strings.ContainsAny(c.HTTPPath, " \t\r\n?#") {
		return fmt.Errorf("--http-path must not contain whitespace, query, or fragment (got %q)", c.HTTPPath)
	}
	if strings.ContainsAny(c.HTTPPath, "{}") {
		return fmt.Errorf("--http-path must not contain ServeMux wildcard braces (got %q)", c.HTTPPath)
	}
	return nil
}

// ValidateDirs ensures required directories for enabled features exist and are writable (fail-fast).
func (c *Config) ValidateDirs() error {
	c.SyncEnabledMap()

	checks := []struct {
		enabled  bool
		flagName string
		dir      string
	}{
		{c.Enabled["task-dag"] || c.Enabled["pace-guard"], "state-dir", c.StateDir},
		{c.Enabled["cache"], "cache-dir", c.CacheDir},
		{c.Enabled["checkpoint"], "checkpoint-root", c.CheckpointRoot},
		{c.Enabled["snippet-manager"], "snippet-root", c.SnippetRoot},
	}
	for _, chk := range checks {
		if !chk.enabled {
			continue
		}
		if err := ensureNamedDir(chk.flagName, chk.dir); err != nil {
			return err
		}
	}
	return nil
}

func ensureNamedDir(flagName, dir string) error {
	if dir == "" {
		return fmt.Errorf("%s must not be empty when feature is enabled", flagName)
	}
	if err := ensureWritableDir(dir); err != nil {
		return fmt.Errorf("%s (%s): %w", flagName, dir, err)
	}
	return nil
}

// ToEnv converts Config into a feature Env.
func (c *Config) ToEnv(logger *slog.Logger, clock Clock) Env {
	if clock == nil {
		clock = SystemClock{}
	}
	return Env{
		Logger:            logger,
		Clock:             clock,
		StateDir:          c.StateDir,
		CacheDir:          c.CacheDir,
		CheckpointDir:     c.CheckpointRoot,
		SnippetDir:        c.SnippetRoot,
		MaxOutputSize:     c.MaxOutputSize,
		CacheMaxTTL:       c.CacheMaxTTL,
		CacheMaxEntrySize: c.CacheMaxEntrySize,
		CacheMaxTotalSize: c.CacheMaxTotalSize,
	}
}

// resolveXDGDir implements the XDG Base Directory specification requirement that
// XDG environment paths must be absolute; relative paths are rejected.
func resolveXDGDir(key, homeDir, fallbackRel string) (string, error) {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if !filepath.IsAbs(val) {
			return "", fmt.Errorf("%s must be an absolute path (got %q)", key, val)
		}
		return filepath.Clean(val), nil
	}
	if strings.TrimSpace(homeDir) == "" {
		return "", fmt.Errorf("cannot resolve %s: HOME directory is unavailable and %s is unset", key, key)
	}
	return filepath.Clean(filepath.Join(homeDir, fallbackRel)), nil
}

func ensureWritableDir(dir string) error {
	if dir == "" {
		return fmt.Errorf("directory path is empty")
	}
	if err := guard.CheckPathAllowed(dir); err != nil {
		return err
	}
	info, err := os.Stat(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
			return mkErr
		}
	} else if !info.IsDir() {
		return fmt.Errorf("path exists and is not a directory")
	}

	probe, err := os.CreateTemp(dir, ".write_probe_*")
	if err != nil {
		return fmt.Errorf("directory is not writable: %w", err)
	}
	probeName := probe.Name()
	_ = probe.Close()
	_ = os.Remove(probeName)
	return nil
}
