package server

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/berquerant/agent-skills/internal/buildinfo"
	"github.com/berquerant/agent-skills/internal/cache"
	"github.com/berquerant/agent-skills/internal/checkpoint"
	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/guard"
	"github.com/berquerant/agent-skills/internal/pace"
	"github.com/berquerant/agent-skills/internal/snippet"
	"github.com/berquerant/agent-skills/internal/snippetmgr"
	"github.com/berquerant/agent-skills/internal/taskdag"
	"github.com/berquerant/agent-skills/internal/worktree"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ServerName is the canonical MCP server implementation name.
const ServerName = "agent-skills-mcp"

const (
	// Gate instructions injected into MCP initialize responses only when the corresponding feature is enabled.
	snippetGateInstruction = "Before running shell commands, call snippet_list and snippet_check_inline; when should_extract is true or approval friction applies, follow command-snippet."
	cacheGateInstruction   = "Before high-cost or remote read-only fetches (APIs, gh/glab, registry queries), call cache_get first and store only idempotent exit-0 raw upstream fetch results (before local pipes like grep/jq) via cache_set per command-cache."
)

// ServerInstructions builds MCP initialize instructions scoped to the enabled features
// so clients are only instructed to call tools registered on this server instance.
// It inspects cfg.Enabled directly and assumes the default feature registry is used
// when called from New with a nil Options.Registry.
func ServerInstructions(enabled map[string]bool) string {
	var lines []string
	if enabled["snippet-manager"] {
		lines = append(lines, snippetGateInstruction)
	}
	if enabled["cache"] {
		lines = append(lines, cacheGateInstruction)
	}
	return strings.Join(lines, "\n")
}

// Options configures optional dependencies for server.New.
type Options struct {
	Registry *feature.Registry // Defaults to DefaultRegistry when nil.
	Clock    feature.Clock     // Defaults to feature.SystemClock when nil.
	ErrOut   io.Writer         // Defaults to os.Stderr when nil.
}

// Instance bundles a configured MCP server and its active features.
type Instance struct {
	MCPServer *mcp.Server
	Active    *feature.Active
	Config    *feature.Config
	logger    *slog.Logger
	logWriter io.Writer
	logFile   *os.File
}

// Close releases active features and closes any open log file.
func (inst *Instance) Close() error {
	var firstErr error
	if inst.Active != nil {
		if err := inst.Active.Close(); err != nil {
			firstErr = err
		}
	}
	if inst.logFile != nil {
		if err := inst.logFile.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// New constructs and validates a server Instance from Config, registering all enabled features
// from opts.Registry (or DefaultRegistry if nil) and writing a single startup summary line to cfg.LogFile (or opts.ErrOut if unset).
func New(cfg *feature.Config, opts Options) (*Instance, error) {
	errOut := opts.ErrOut
	if errOut == nil {
		errOut = os.Stderr
	}

	if err := cfg.ValidateDirs(); err != nil {
		return nil, fmt.Errorf("validate directories: %w", err)
	}

	logSetup, err := setupLogger(cfg, errOut)
	if err != nil {
		return nil, err
	}

	reg, err := ensureRegistry(opts.Registry)
	if err != nil {
		closeLogFile(logSetup.file)
		return nil, err
	}

	version := buildinfo.Version()
	mcpSrv := mcp.NewServer(&mcp.Implementation{
		Name:    ServerName,
		Version: version,
	}, &mcp.ServerOptions{
		Instructions: ServerInstructions(cfg.Enabled),
	})

	env := cfg.ToEnv(logSetup.logger, opts.Clock)
	active, err := reg.RegisterEnabled(mcpSrv, env, cfg.Enabled)
	if err != nil {
		closeLogFile(logSetup.file)
		return nil, err
	}

	enabledNames := make([]string, 0, len(active.Features))
	for _, f := range active.Features {
		enabledNames = append(enabledNames, f.Name())
	}

	// Emit single startup summary line to logWriter (stderr or log file; never stdout).
	_, _ = fmt.Fprintf(
		logSetup.writer,
		"%s (%s) started: features=[%s] tools=[%s]\n",
		ServerName,
		version,
		strings.Join(enabledNames, ","),
		strings.Join(active.ToolNames, ","),
	)

	return &Instance{
		MCPServer: mcpSrv,
		Active:    active,
		Config:    cfg,
		logger:    logSetup.logger,
		logWriter: logSetup.writer,
		logFile:   logSetup.file,
	}, nil
}

type loggerSetup struct {
	logger *slog.Logger
	writer io.Writer
	file   *os.File
}

func setupLogger(cfg *feature.Config, errOut io.Writer) (loggerSetup, error) {
	logWriter := errOut
	var openedFile *os.File
	if cfg.LogFile != "" {
		if err := guard.CheckPathAllowed(cfg.LogFile); err != nil {
			return loggerSetup{}, fmt.Errorf("log file path denied: %w", err)
		}
		logDir := filepath.Dir(cfg.LogFile)
		logBase := filepath.Base(cfg.LogFile)
		root, err := os.OpenRoot(logDir)
		if err != nil {
			return loggerSetup{}, fmt.Errorf("open log file %s: %w", cfg.LogFile, err)
		}
		f, err := root.OpenFile(logBase, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		_ = root.Close()
		if err != nil {
			return loggerSetup{}, fmt.Errorf("open log file %s: %w", cfg.LogFile, err)
		}
		openedFile = f
		logWriter = f
	}

	level, err := parseLogLevel(cfg.LogLevel)
	if err != nil {
		closeLogFile(openedFile)
		return loggerSetup{}, err
	}

	logger := slog.New(slog.NewTextHandler(logWriter, &slog.HandlerOptions{Level: level}))
	return loggerSetup{
		logger: logger,
		writer: logWriter,
		file:   openedFile,
	}, nil
}

// DefaultRegistry constructs the canonical feature.Registry containing all built-in MCP features.
func DefaultRegistry() (*feature.Registry, error) {
	reg := feature.NewRegistry()
	byName := map[string]feature.Feature{
		"cache":            cache.NewFeature(),
		"task-dag":         taskdag.NewFeature(),
		"snippet-analyzer": snippet.NewFeature(),
		"snippet-manager":  snippetmgr.NewFeature(),
		"checkpoint":       checkpoint.NewFeature(),
		"pace-guard":       pace.NewFeature(),
		"worktree":         worktree.NewFeature(),
	}
	for _, name := range feature.FeatureNames {
		if f, ok := byName[name]; ok {
			if err := reg.Add(f); err != nil {
				return nil, err
			}
		}
	}
	return reg, nil
}

func ensureRegistry(reg *feature.Registry) (*feature.Registry, error) {
	if reg != nil {
		return reg, nil
	}
	return DefaultRegistry()
}

func closeLogFile(f *os.File) {
	if f != nil {
		_ = f.Close()
	}
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning", "":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelWarn, fmt.Errorf("invalid --log-level %q (expected debug, info, warn, error)", raw)
	}
}
