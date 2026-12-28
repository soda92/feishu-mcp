package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/soda92/feishu-mcp/internal/config"
	"github.com/soda92/feishu-mcp/internal/inbox"
	"github.com/soda92/feishu-mcp/internal/state"
)

type fakeRunner struct{}

func (f *fakeRunner) Run(_ context.Context, args []string, _ string, _ time.Duration) (map[string]any, error) {
	if len(args) > 0 && args[0] == "whoami" {
		return map[string]any{"identity": "bot", "available": true, "tokenStatus": "ready"}, nil
	}
	return map[string]any{"ok": true, "data": map[string]any{"messages": []any{}}}, nil
}

func TestStatusAndMentionsAPI(t *testing.T) {
	cfg := config.Config{
		LarkCLI: "lark-cli", DefaultChatID: "oc_a", AllowedChatIDs: map[string]bool{"oc_a": true},
		StateDB: filepath.Join(t.TempDir(), "state.db"), TimeoutSeconds: 10,
	}
	store, err := state.Open(cfg.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	_, _, _ = store.UpsertMentions([]state.Mention{{MessageID: "om_1", ChatID: "oc_a", CreateTime: "2026-12-28 10:00", TextMD: "hello"}}, time.Now())
	svc := inbox.New(cfg, &fakeRunner{}, store)
	r := NewRouter(svc, "")
	for _, path := range []string{"/api/status", "/api/mentions", "/api/search?query=x"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", path, w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s invalid json: %v", path, err)
		}
	}
}

func TestEmbeddedDashboardIsServed(t *testing.T) {
	cfg := config.Config{
		LarkCLI: "lark-cli", DefaultChatID: "oc_a", AllowedChatIDs: map[string]bool{"oc_a": true},
		StateDB: filepath.Join(t.TempDir(), "state.db"), TimeoutSeconds: 10,
	}
	store, err := state.Open(cfg.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	svc := inbox.New(cfg, &fakeRunner{}, store)
	r := NewRouter(svc, "")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<div id=\"app\">") {
		t.Fatalf("root status=%d body=%s", w.Code, w.Body.String())
	}
}
