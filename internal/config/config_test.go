package config

import (
	"os"
	"path/filepath"
	"testing"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"FEISHU_MCP_CONFIG", "FEISHU_MCP_LARK_CLI", "FEISHU_MCP_DEFAULT_CHAT_ID",
		"FEISHU_MCP_ALLOWED_CHAT_IDS", "FEISHU_MCP_DEFAULT_FOLDER_TOKEN",
		"FEISHU_MCP_ALLOWED_FOLDER_TOKENS", "FEISHU_MCP_STATE_DB", "FEISHU_MCP_BOT_OPEN_ID",
		"FEISHU_MCP_WEB_AUTO_START", "FEISHU_MCP_WEB_ADDR",
	} {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
}

func TestLoadConfigFromFileAndWhitelist(t *testing.T) {
	clearConfigEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	data := `{"default_chat_id":"oc_default","allowed_chat_ids":["oc_other"],"default_folder_token":"fld_default","timeout_seconds":30,"state_db":"/tmp/state.db"}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FEISHU_MCP_CONFIG", path)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LarkCLI != "lark-cli" || cfg.DefaultChatID != "oc_default" {
		t.Fatalf("unexpected cfg: %#v", cfg)
	}
	if !cfg.AllowedChatIDs["oc_default"] || !cfg.AllowedChatIDs["oc_other"] {
		t.Fatalf("whitelist wrong: %#v", cfg.AllowedChatIDs)
	}
	if got, err := cfg.ResolveChatID(""); err != nil || got != "oc_default" {
		t.Fatalf("resolve default: %q %v", got, err)
	}
	if _, err := cfg.ResolveChatID("oc_blocked"); err == nil {
		t.Fatal("expected whitelist error")
	}
	if _, err := cfg.ResolveFolderToken("fld_blocked"); err == nil {
		t.Fatal("expected folder whitelist error")
	}
	if cfg.StateDB != "/tmp/state.db" || cfg.TimeoutSeconds != 30 {
		t.Fatalf("unexpected state/timeout: %#v", cfg)
	}
}

func TestLoadConfigEnvOverrides(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("FEISHU_MCP_CONFIG", filepath.Join(t.TempDir(), "missing.json"))
	t.Setenv("FEISHU_MCP_LARK_CLI", "/opt/bin/lark-cli")
	t.Setenv("FEISHU_MCP_DEFAULT_CHAT_ID", "oc_env")
	t.Setenv("FEISHU_MCP_ALLOWED_CHAT_IDS", "oc_env,oc_env2")
	t.Setenv("FEISHU_MCP_DEFAULT_FOLDER_TOKEN", "fld_env")
	t.Setenv("FEISHU_MCP_STATE_DB", "/tmp/env-state.db")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LarkCLI != "/opt/bin/lark-cli" || cfg.DefaultChatID != "oc_env" {
		t.Fatalf("unexpected cfg: %#v", cfg)
	}
	if !cfg.AllowedChatIDs["oc_env2"] || !cfg.AllowedFolderTokens["fld_env"] {
		t.Fatalf("whitelist wrong: %#v", cfg)
	}
	if cfg.StateDB != "/tmp/env-state.db" {
		t.Fatalf("state db = %s", cfg.StateDB)
	}
}

func TestReadChatIDsRequireWhitelist(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("FEISHU_MCP_CONFIG", filepath.Join(t.TempDir(), "missing.json"))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.ResolveReadChatIDs(""); err == nil {
		t.Fatal("expected error without whitelist")
	}
	cfg.AllowedChatIDs["oc_a"] = true
	ids, err := cfg.ResolveReadChatIDs("")
	if err != nil || len(ids) != 1 || ids[0] != "oc_a" {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
	if _, err := cfg.ResolveReadChatIDs("oc_bad"); err == nil {
		t.Fatal("expected whitelist error")
	}
}

func TestWebConfigDefaultsAndOverrides(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("FEISHU_MCP_CONFIG", filepath.Join(t.TempDir(), "missing.json"))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.WebAutoStart || cfg.WebAddr != "127.0.0.1:17890" {
		t.Fatalf("unexpected web defaults: %+v", cfg)
	}
	t.Setenv("FEISHU_MCP_WEB_AUTO_START", "false")
	t.Setenv("FEISHU_MCP_WEB_ADDR", "127.0.0.1:18888")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WebAutoStart || cfg.WebAddr != "127.0.0.1:18888" {
		t.Fatalf("unexpected web overrides: %+v", cfg)
	}
}
