package server_test

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/berquerant/agent-skills/internal/server"
	"github.com/berquerant/agent-skills/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHTTPTestInstance(t *testing.T, extraArgs ...string) (*server.Instance, *bytes.Buffer) {
	t.Helper()
	tmp := t.TempDir()
	args := []string{
		"--transport=http",
		"--state-dir=" + tmp + "/state",
		"--cache-dir=" + tmp + "/cache",
		"--checkpoint-root=" + tmp + "/checkpoints",
		"--snippet-root=" + tmp + "/snippets",
	}
	args = append(args, extraArgs...)
	cfg, err := feature.ParseConfig(args, tmp)
	require.NoError(t, err)

	var stderrBuf bytes.Buffer
	inst, err := server.New(cfg, server.Options{ErrOut: &stderrBuf})
	require.NoError(t, err)
	t.Cleanup(func() { _ = inst.Close() })
	return inst, &stderrBuf
}

func TestHTTPTransportSessions(t *testing.T) {
	tests := []struct {
		name      string
		extraArgs []string
		endpoint  string
	}{
		{
			name:     "stateless session on default /mcp path",
			endpoint: "/mcp",
		},
		{
			name:      "stateless session on custom path",
			extraArgs: []string{"--http-path=/custom/mcp"},
			endpoint:  "/custom/mcp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inst, _ := newHTTPTestInstance(t, tt.extraArgs...)
			ts := httptest.NewServer(inst.NewHTTPHandler())
			t.Cleanup(ts.Close)

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			client := mcp.NewClient(&mcp.Implementation{Name: "http-test", Version: "1.0"}, nil)
			transport := &mcp.StreamableClientTransport{
				Endpoint:             ts.URL + tt.endpoint,
				DisableStandaloneSSE: true,
			}
			session, err := client.Connect(ctx, transport, nil)
			require.NoError(t, err)
			t.Cleanup(func() { _ = session.Close() })

			listRes, err := session.ListTools(ctx, nil)
			require.NoError(t, err)
			assert.NotEmpty(t, listRes.Tools)

			callRes, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      "snippet_audit",
				Arguments: map[string]any{"code": "echo ok"},
			})
			require.NoError(t, err)
			assert.False(t, callRes.IsError)
			assert.Contains(t, testutil.FirstTextContent(t, callRes), `"ok":true`)
		})
	}
}

func TestHTTPTransportConcurrentClients(t *testing.T) {
	inst, _ := newHTTPTestInstance(t)
	ts := httptest.NewServer(inst.NewHTTPHandler())
	t.Cleanup(ts.Close)

	const clientCount = 4
	var wg sync.WaitGroup
	errCh := make(chan error, clientCount)

	for range clientCount {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			client := mcp.NewClient(&mcp.Implementation{Name: "http-concurrent", Version: "1.0"}, nil)
			session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
				Endpoint:             ts.URL + feature.DefaultHTTPPath,
				DisableStandaloneSSE: true,
			}, nil)
			if err != nil {
				errCh <- err
				return
			}
			defer func() { _ = session.Close() }()

			if _, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      "snippet_audit",
				Arguments: map[string]any{"code": "echo hello"},
			}); err != nil {
				errCh <- err
			}
		})
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.NoError(t, err)
	}
}

func TestHTTPHealthzAndSecurity(t *testing.T) {
	inst, _ := newHTTPTestInstance(t)
	ts := httptest.NewServer(inst.NewHTTPHandler())
	t.Cleanup(ts.Close)

	tests := []struct {
		name     string
		method   string
		path     string
		host     string
		wantCode int
		wantBody string
	}{
		{
			name:     "healthz returns 200 ok",
			method:   http.MethodGet,
			path:     server.HealthzPath,
			wantCode: http.StatusOK,
			wantBody: `{"status":"ok"}`,
		},
		{
			name:     "non-localhost Host header rejected by DNS rebinding protection",
			method:   http.MethodPost,
			path:     feature.DefaultHTTPPath,
			host:     "evil.example.com",
			wantCode: http.StatusForbidden,
		},
		{
			name:     "GET /mcp rejected with 405 in stateless mode",
			method:   http.MethodGet,
			path:     feature.DefaultHTTPPath,
			wantCode: http.StatusMethodNotAllowed,
		},
		{
			name:     "DELETE /mcp rejected with 405 in stateless mode",
			method:   http.MethodDelete,
			path:     feature.DefaultHTTPPath,
			wantCode: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tt.method, ts.URL+tt.path, nil)
			require.NoError(t, err)
			if tt.host != "" {
				req.Host = tt.host
			}
			resp, err := ts.Client().Do(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			assert.Equal(t, tt.wantCode, resp.StatusCode)
			if tt.wantBody != "" {
				assert.Contains(t, string(body), tt.wantBody)
			}
		})
	}
}

func TestHTTPRequestBodyLimit(t *testing.T) {
	inst, _ := newHTTPTestInstance(t)
	ts := httptest.NewServer(inst.NewHTTPHandler())
	t.Cleanup(ts.Close)

	oversized := bytes.NewReader(bytes.Repeat([]byte("a"), 17*1024*1024))
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+feature.DefaultHTTPPath, oversized)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	resp, err := ts.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.GreaterOrEqual(t, resp.StatusCode, http.StatusBadRequest)
	assert.Less(t, resp.StatusCode, http.StatusInternalServerError)
}

func TestHTTPServeListenerGracefulShutdown(t *testing.T) {
	inst, logBuf := newHTTPTestInstance(t)
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	errCh := make(chan error, 1)
	go func() {
		errCh <- inst.ServeListener(ctx, ln)
	}()

	url := "http://" + ln.Addr().String() + server.HealthzPath
	require.Eventually(t, func() bool {
		req, reqErr := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
		if reqErr != nil {
			return false
		}
		resp, doErr := http.DefaultClient.Do(req)
		if doErr != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond)

	cancel()
	require.NoError(t, <-errCh)
	assert.Contains(t, logBuf.String(), "listening on http://"+ln.Addr().String()+"/mcp")
	assert.Contains(t, logBuf.String(), "healthz=/healthz")
}
