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
	"strings"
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

func discoverMappedPort(t *testing.T, containerName, containerPort string) string {
	t.Helper()
	var hostPort string
	require.Eventually(t, func() bool {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		// #nosec G204 -- Queries port mapping of the ephemeral named container created by this test.
		out, err := exec.CommandContext(ctx, "docker", "port", containerName, containerPort+"/tcp").Output()
		if err != nil {
			return false
		}
		line := strings.TrimSpace(string(out))
		if i := strings.IndexByte(line, '\n'); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		_, port, splitErr := net.SplitHostPort(line)
		if splitErr != nil || port == "" {
			return false
		}
		hostPort = port
		return true
	}, httpReadyTimeout, 100*time.Millisecond, "discover mapped host port for %s", containerName)
	return hostPort
}

func startMCPHTTPContainer(t *testing.T, dataDir string) (string, *lockedBuffer) {
	t.Helper()

	containerName := fmt.Sprintf("agent-skills-mcp-http-e2e-%d", time.Now().UnixNano())
	args := []string{
		"run", "--rm", "--name", containerName,
		"--pull=never",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"-p", fmt.Sprintf("127.0.0.1::%s", httpContainerPort),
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
		stopCtx, stopCancel := context.WithTimeout(context.Background(), containerStopWait+5*time.Second)
		defer stopCancel()
		// #nosec G204 -- Stops the ephemeral named container created by this test.
		if err := exec.CommandContext(stopCtx, "docker", "stop", "-t", "5", containerName).Run(); err != nil {
			t.Logf("docker stop %s failed: %v; attempting force removal", containerName, err)
			rmCtx, rmCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer rmCancel()
			// #nosec G204 -- Force-removes the ephemeral named container created by this test on stop failure.
			_ = exec.CommandContext(rmCtx, "docker", "rm", "-f", containerName).Run()
		}
		_ = cmd.Wait()
	})

	hostPort := discoverMappedPort(t, containerName, httpContainerPort)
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
