//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

const (
	// Default local image coordinates matching docker-bake.hcl for CI E2E runs.
	defaultImageRegistry = "local"
	defaultImageTag      = "ci"
	// Graceful container shutdown wait and generous MCP handshake/call timeouts for slow CI runners.
	containerStopWait = 5 * time.Second
	connectTimeout    = 30 * time.Second
	toolCallTimeout   = 30 * time.Second
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func imageRegistry() string {
	return envOrDefault("IMAGE_REGISTRY", defaultImageRegistry)
}

func imageTag() string {
	return envOrDefault("IMAGE_TAG", defaultImageTag)
}

func mcpImage() string {
	return imageRegistry() + "/agent-skills-mcp:" + imageTag()
}

func lintImage() string {
	return imageRegistry() + "/agent-skills-lint:" + imageTag()
}

func expectedVersion() string {
	return envOrDefault("VERSION", imageTag())
}

// dockerHardeningFlags returns the exact container hardening flags documented
// in README.md and docs/mcp.md for running the rootless distroless images.
func dockerHardeningFlags() []string {
	return []string{
		"--rm",
		"--pull=never",
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
	}
}

func newTempDataDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "agent-skills-mcp-e2e-*")
	require.NoError(t, err)
	resolved, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	// Container runs as rootless UID/GID 65532:65532; make the test-only temp bind mount writable on Linux CI
	// without adding --user to the documented README docker run invocation.
	require.NoError(t, os.Chmod(resolved, 0o777))
	// Use os.MkdirTemp + best-effort cleanup instead of t.TempDir() because the container creates
	// 0700 subdirectories owned by UID 65532, which non-root Linux CI runners cannot unlink directly.
	t.Cleanup(func() {
		_ = os.RemoveAll(resolved)
	})
	return resolved
}

// toolTracker records every tools/call invocation across container sessions so
// the suite can mechanically assert 100% coverage of tools/list at the end.
type toolTracker struct {
	mu     sync.Mutex
	called map[string]int
}

func newToolTracker() *toolTracker {
	return &toolTracker{called: make(map[string]int)}
}

func (tr *toolTracker) record(name string) {
	if tr == nil {
		return
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.called[name]++
}

func (tr *toolTracker) assertAllCovered(t *testing.T, advertised []string) {
	t.Helper()
	tr.mu.Lock()
	defer tr.mu.Unlock()

	var missing []string
	for _, name := range advertised {
		if tr.called[name] == 0 {
			missing = append(missing, name)
		}
	}
	slices.Sort(missing)
	require.Empty(t, missing, "advertised MCP tools were never exercised in E2E tests")
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type mcpHarness struct {
	session *mcp.ClientSession
	stderr  *lockedBuffer
	tracker *toolTracker
	closed  bool
}

// startMCPContainer launches the agent-skills-mcp container using the exact
// README command (hardened flags, /data bind mount, default CMD ["serve"])
// and connects an official MCP Go SDK client over stdio.
func startMCPContainer(t *testing.T, dataDir string, tracker *toolTracker) *mcpHarness {
	t.Helper()

	args := []string{"run", "-i"}
	args = append(args, dockerHardeningFlags()...)
	args = append(args, "-v", dataDir+":/data", mcpImage())

	var stderrBuf lockedBuffer
	// #nosec G204 -- E2E test intentionally launches the configured local Docker image with fixed README flags.
	cmd := exec.Command("docker", args...)
	cmd.Stderr = &stderrBuf

	transport := &mcp.CommandTransport{
		Command:           cmd,
		TerminateDuration: containerStopWait,
	}

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "agent-skills-mcp-e2e",
		Version: "1.0.0",
	}, nil)

	ctx, cancel := context.WithTimeout(t.Context(), connectTimeout)
	defer cancel()

	session, err := client.Connect(ctx, transport, nil)
	require.NoError(t, err, "connect to MCP container failed; stderr:\n%s", stderrBuf.String())

	h := &mcpHarness{
		session: session,
		stderr:  &stderrBuf,
		tracker: tracker,
	}
	t.Cleanup(func() {
		h.Close(t)
	})
	return h
}

func (h *mcpHarness) Close(t *testing.T) {
	t.Helper()
	if h.closed {
		return
	}
	h.closed = true
	require.NoError(t, h.session.Close(), "close MCP container session; stderr:\n%s", h.stderr.String())
}

func (h *mcpHarness) listToolNames(t *testing.T) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), toolCallTimeout)
	defer cancel()

	res, err := h.session.ListTools(ctx, nil)
	require.NoError(t, err, "tools/list failed; stderr:\n%s", h.stderr.String())

	names := make([]string, 0, len(res.Tools))
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	return names
}

func callToolJSON[T any](t *testing.T, h *mcpHarness, name string, args map[string]any) T {
	t.Helper()
	h.tracker.record(name)

	ctx, cancel := context.WithTimeout(t.Context(), toolCallTimeout)
	defer cancel()

	res, err := h.session.CallTool(ctx, &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	require.NoError(t, err, "CallTool(%s) RPC error; stderr:\n%s", name, h.stderr.String())

	text := firstTextContent(t, name, res)
	require.False(t, res.IsError, "CallTool(%s) returned tool error: %s\nstderr:\n%s", name, text, h.stderr.String())

	var out T
	require.NoError(t, json.Unmarshal([]byte(text), &out), "unmarshal %s output: %s", name, text)
	return out
}

func firstTextContent(t *testing.T, name string, res *mcp.CallToolResult) string {
	t.Helper()
	require.NotNil(t, res, "CallTool(%s) returned nil result", name)
	require.NotEmpty(t, res.Content, "CallTool(%s) returned empty content", name)
	tc, ok := res.Content[0].(*mcp.TextContent)
	require.True(t, ok, "CallTool(%s) content[0] is %T, want *mcp.TextContent", name, res.Content[0])
	return tc.Text
}
