package mcpserver

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/soda92/feishu-mcp/internal/config"
	"github.com/soda92/feishu-mcp/internal/inbox"
	"github.com/soda92/feishu-mcp/internal/state"
)

type fakeRunner struct {
	fn func(args []string) (map[string]any, error)
}

func (f *fakeRunner) Run(_ context.Context, args []string, _ string, _ time.Duration) (map[string]any, error) {
	return f.fn(args)
}

func TestServerRegistersExpectedTools(t *testing.T) {
	cfg := config.Config{
		LarkCLI: "lark-cli", DefaultChatID: "oc_a",
		AllowedChatIDs:      map[string]bool{"oc_a": true},
		AllowedFolderTokens: map[string]bool{"fld_a": true},
		DefaultFolderToken:  "fld_a", TimeoutSeconds: 10,
		StateDB: filepath.Join(t.TempDir(), "state.db"),
	}
	store, err := state.Open(cfg.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	runner := &fakeRunner{fn: func(args []string) (map[string]any, error) {
		if len(args) > 0 && args[0] == "whoami" {
			return map[string]any{"identity": "bot", "available": true, "tokenStatus": "ready"}, nil
		}
		return map[string]any{"ok": true, "data": map[string]any{"messages": []any{}}}, nil
	}}
	svc := inbox.New(cfg, runner, store)
	server := NewServer(svc)
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	res, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tool := range res.Tools {
		names[tool.Name] = true
	}
	for _, want := range []string{
		"lark_status", "send_message", "reply_to_message", "create_docx", "append_docx_markdown",
		"search_messages", "sync_mentions", "list_mentions", "get_thread", "mark_mention",
	} {
		if !names[want] {
			t.Fatalf("missing tool %s; got %v", want, names)
		}
	}
	call, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_mentions", Arguments: map[string]any{"limit": 5}})
	if err != nil || call.IsError {
		t.Fatalf("call list_mentions: %v %+v", err, call)
	}
}
