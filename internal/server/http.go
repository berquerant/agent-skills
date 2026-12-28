package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/berquerant/agent-skills/internal/feature"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// HealthzPath is the fixed HTTP liveness endpoint path registered alongside the MCP endpoint.
const HealthzPath = "/healthz"

const (
	// httpReadHeaderTimeout mitigates slowloris header stalls without capping long-lived SSE response streams.
	httpReadHeaderTimeout = 10 * time.Second
	// httpReadTimeout bounds total request header and body read time to mitigate slow-body DoS without capping SSE responses.
	httpReadTimeout = 30 * time.Second
	// httpIdleTimeout bounds idle keep-alive connections between HTTP requests.
	httpIdleTimeout = 120 * time.Second
	// httpShutdownTimeout gives in-flight requests a short window to drain on SIGINT/SIGTERM.
	httpShutdownTimeout = 5 * time.Second
	// maxHTTPRequestBodyBytes caps incoming JSON-RPC request bodies at 16 MiB (headroom above the 10 MiB default cache entry limit).
	maxHTTPRequestBodyBytes int64 = 16 * 1024 * 1024
)

// NewHTTPHandler constructs an http.Handler serving the stateless Streamable HTTP MCP
// transport at Config.HTTPPath (defaulting to feature.DefaultHTTPPath) and GET /healthz
// when the two paths do not collide. Because the handler is always stateless, GET and
// DELETE requests to the MCP endpoint return 405 Method Not Allowed.
//
// Cross-origin protection and the SDK's built-in localhost DNS rebinding protection
// are enabled by default.
func (inst *Instance) NewHTTPHandler() http.Handler {
	httpPath := inst.Config.HTTPPath
	if httpPath == "" {
		httpPath = feature.DefaultHTTPPath
	}

	opts := &mcp.StreamableHTTPOptions{
		Stateless:                  true, // All tool state is persisted on disk; avoids session tracking and sticky-session requirements.
		Logger:                     inst.logger,
		DisableLocalhostProtection: false,
	}
	mcpHandler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return inst.MCPServer
	}, opts)

	protectedMCP := limitRequestBody(maxHTTPRequestBodyBytes, http.NewCrossOriginProtection().Handler(mcpHandler))

	mux := http.NewServeMux()
	mux.Handle(httpPath, protectedMCP)
	if httpPath != HealthzPath {
		mux.HandleFunc("GET "+HealthzPath, handleHealthz)
	}
	return mux
}

func limitRequestBody(maxBytes int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		}
		next.ServeHTTP(w, r)
	})
}

func isNonLoopbackListener(addr net.Addr) bool {
	tcpAddr, ok := addr.(*net.TCPAddr)
	if !ok || tcpAddr.IP == nil {
		return false
	}
	return !tcpAddr.IP.IsLoopback()
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}` + "\n"))
}

// ServeHTTP listens on addr (defaulting to Config.HTTPAddr or feature.DefaultHTTPAddr)
// and serves the Streamable HTTP MCP endpoint until ctx is canceled.
func (inst *Instance) ServeHTTP(ctx context.Context, addr string) error {
	if addr == "" {
		addr = inst.Config.HTTPAddr
	}
	if addr == "" {
		addr = feature.DefaultHTTPAddr
	}

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	return inst.ServeListener(ctx, ln)
}

// ServeListener serves the Streamable HTTP MCP endpoint over an already-bound listener
// until ctx is canceled, then drains active requests within httpShutdownTimeout.
func (inst *Instance) ServeListener(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           inst.NewHTTPHandler(),
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		IdleTimeout:       httpIdleTimeout,
	}

	httpPath := inst.Config.HTTPPath
	if httpPath == "" {
		httpPath = feature.DefaultHTTPPath
	}

	writer := inst.logWriter
	if writer == nil {
		writer = os.Stderr
	}
	if isNonLoopbackListener(ln.Addr()) {
		_, _ = fmt.Fprintf(
			writer,
			"%s WARNING: listening on non-loopback address %s without authentication; isolate behind a container network or loopback port forward\n",
			ServerName,
			ln.Addr().String(),
		)
	}
	_, _ = fmt.Fprintf(
		writer,
		"%s listening on http://%s%s (stateless=true, healthz=%s)\n",
		ServerName,
		ln.Addr().String(),
		httpPath,
		HealthzPath,
	)

	errCh := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), httpShutdownTimeout)
		defer cancel()
		shutdownErr := srv.Shutdown(shutdownCtx)
		serveErr := <-errCh
		if shutdownErr != nil {
			return fmt.Errorf("http shutdown: %w", shutdownErr)
		}
		return serveErr
	}
}
