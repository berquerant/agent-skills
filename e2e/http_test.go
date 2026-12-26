//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// httpContainerPort matches the default server HTTP port inside the container.
	httpContainerPort = "7999"
	// httpReadyTimeout bounds how long E2E waits for /healthz after starting a container.
	httpReadyTimeout = 15 * time.Second
)

func reserveLoopbackPort(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	_, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)
	return port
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

func startMCPHTTPContainer(t *testing.T, dataDir string) (string, *lockedBuffer) {
	t.Helper()

	hostPort := reserveLoopbackPort(t)
	containerName := fmt.Sprintf("agent-skills-mcp-http-e2e-%d", time.Now().UnixNano())
	args := []string{
		"run", "--rm", "--name", containerName,
		"--pull=never",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"-p", fmt.Sprintf("127.0.0.1:%s:%s", hostPort, httpContainerPort),
		"-v", dataDir + ":/data",
		mcpImage(),
		"serve",
		"--transport=http",
		"--http-addr=0.0.0.0:" + httpContainerPort,
	}

	var stderrBuf lockedBuffer
	// #nosec G204 -- E2E test launches the configured local Docker image with fixed hardened flags.
	cmd := exec.Command("docker", args...)
	cmd.Stderr = &stderrBuf
	require.NoError(t, cmd.Start(), "start HTTP MCP container")

	t.Cleanup(func() {
		stopCtx, stopCancel := context.WithTimeout(context.Background(), containerStopWait)
		defer stopCancel()
		// #nosec G204 -- Stops the ephemeral named container created by this test.
		_ = exec.CommandContext(stopCtx, "docker", "stop", "-t", "5", containerName).Run()
		_ = cmd.Wait()
	})

	baseURL := "http://127.0.0.1:" + hostPort
	waitForHealthz(t, baseURL, &stderrBuf)
	return baseURL, &stderrBuf
}

func waitForHealthz(t *testing.T, baseURL string, stderrBuf *lockedBuffer) {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	healthURL := baseURL + server.HealthzPath
	require.Eventually(t, func() bool {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, healthURL, nil)
		if err != nil {
			return false
		}
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK && bytes.Contains(body, []byte(`{"status":"ok"}`))
	}, httpReadyTimeout, 100*time.Millisecond, "HTTP MCP container did not become healthy; stderr:\n%s", stderrBuf.String())
}

// TestMCPContainerHTTPTransport verifies the rootless distroless agent-skills-mcp image
// running with --transport=http (always stateless):
//   - GET /healthz returns 200 OK with {"status":"ok"}.
//   - GET and DELETE against /mcp return 405 Method Not Allowed.
//   - initialize and tools/list advertise expectedVersion() and all 37 tools.
//   - tools/call executes cleanly over Streamable HTTP.
func TestMCPContainerHTTPTransport(t *testing.T) {
	dataDir := newTempDataDir(t)
	baseURL, stderrBuf := startMCPHTTPContainer(t, dataDir)
	endpoint := baseURL + feature.DefaultHTTPPath

	assertStatelessMethodNotAllowed(t, endpoint)

	ctx, cancel := context.WithTimeout(t.Context(), connectTimeout)
	defer cancel()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "agent-skills-mcp-http-e2e",
		Version: "1.0.0",
	}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             endpoint,
		DisableStandaloneSSE: true,
	}, nil)
	require.NoError(t, err, "HTTP MCP connect failed; stderr:\n%s", stderrBuf.String())
	t.Cleanup(func() { _ = session.Close() })

	initRes := session.InitializeResult()
	require.NotNil(t, initRes)
	require.NotNil(t, initRes.ServerInfo)
	assert.Equal(t, server.ServerName, initRes.ServerInfo.Name)
	assert.Equal(t, expectedVersion(), initRes.ServerInfo.Version)

	toolsRes, err := session.ListTools(ctx, nil)
	require.NoError(t, err)
	assert.Len(t, toolsRes.Tools, expectedToolCount)

	callRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "snippet_audit",
		Arguments: map[string]any{"code": "echo ok"},
	})
	require.NoError(t, err)
	assert.False(t, callRes.IsError)
	assert.Contains(t, firstTextContent(t, "snippet_audit", callRes), `"ok":true`)
}

func assertStatelessMethodNotAllowed(t *testing.T, endpoint string) {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		req, err := http.NewRequestWithContext(t.Context(), method, endpoint, nil)
		require.NoError(t, err)
		resp, err := client.Do(req)
		require.NoError(t, err)
		_ = resp.Body.Close()
		assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode, "stateless %s %s should return 405", method, endpoint)
	}
}
