package larkcli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soda92/feishu-mcp/internal/config"
)

func writeScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lark-cli")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunParsesOKAndWhoami(t *testing.T) {
	script := writeScript(t, `echo '{"ok":true,"identity":"bot","data":{"x":1}}'`)
	cfg := config.Config{LarkCLI: script, TimeoutSeconds: 10}
	payload, err := New(cfg).Run(context.Background(), []string{"im", "+messages-send"}, "", 0)
	if err != nil || payload["ok"] != true {
		t.Fatalf("payload=%v err=%v", payload, err)
	}
	script2 := writeScript(t, `echo '{"identity":"bot","available":true,"tokenStatus":"ready"}'`)
	cfg.LarkCLI = script2
	payload, err = New(cfg).Run(context.Background(), []string{"whoami"}, "", 0)
	if err != nil || payload["identity"] != "bot" {
		t.Fatalf("whoami payload=%v err=%v", payload, err)
	}
}

func TestRunReportsErrorHint(t *testing.T) {
	script := writeScript(t, `echo '{"ok":false,"error":{"type":"permission","subtype":"missing_scope","message":"missing scope","hint":"add im:message:send_as_bot"}}'; exit 1`)
	cfg := config.Config{LarkCLI: script, TimeoutSeconds: 10}
	_, err := New(cfg).Run(context.Background(), []string{"im", "+messages-search"}, "", 0)
	if err == nil || !strings.Contains(err.Error(), "missing scope") || !strings.Contains(err.Error(), "im:message:send_as_bot") {
		t.Fatalf("unexpected err: %v", err)
	}
}
