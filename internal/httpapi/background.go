package httpapi

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/soda92/feishu-mcp/internal/inbox"
)

// StartBackground starts the local dashboard in the background for MCP sessions.
// If the address is already served by another feishu-mcp instance, it reuses it.
func StartBackground(ctx context.Context, svc *inbox.Service, addr, webDir string, logf func(string, ...any)) (string, bool) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", false
	}
	if logf == nil {
		logf = func(string, ...any) {}
	}
	baseURL := webURL(addr)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if reachableStatus(baseURL) {
			logf("feishu-mcp web already running: %s", baseURL)
			return baseURL, true
		}
		logf("feishu-mcp web skipped (listen %s failed: %v)", addr, err)
		return "", false
	}
	srv := &http.Server{Handler: NewRouter(svc, webDir), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logf("feishu-mcp web stopped: %v", err)
		}
	}()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	logf("feishu-mcp web dashboard: %s", baseURL)
	return baseURL, true
}

func webURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err == nil {
		if host == "" || host == "0.0.0.0" || host == "::" {
			host = "127.0.0.1"
		}
		return "http://" + net.JoinHostPort(host, port)
	}
	return "http://" + addr
}

func reachableStatus(baseURL string) bool {
	client := &http.Client{Timeout: 400 * time.Millisecond}
	resp, err := client.Get(baseURL + "/api/status")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	text := string(body)
	return strings.Contains(text, "lark_cli") && strings.Contains(text, "state_db")
}
