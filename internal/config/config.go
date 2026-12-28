// Package config loads feishu-mcp configuration from env + config JSON.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const DefaultConfigPath = "~/.config/feishu-mcp/config.json"
const DefaultStateDB = "~/.local/share/feishu-mcp/state.db"

type Config struct {
	LarkCLI              string
	DefaultChatID        string
	AllowedChatIDs       map[string]bool
	DefaultFolderToken   string
	AllowedFolderTokens  map[string]bool
	TimeoutSeconds       int
	StateDB              string
	BotOpenID            string
	DefaultLookbackHours int
	WebAutoStart         bool
	WebAddr              string
}

func expandHome(path string) string {
	if path == "" {
		return ""
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			if path == "~" {
				return home
			}
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func ConfigPath() string {
	if raw := strings.TrimSpace(os.Getenv("FEISHU_MCP_CONFIG")); raw != "" {
		return expandHome(raw)
	}
	return expandHome(DefaultConfigPath)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (c Config) AllowedChatList() []string { return sortedKeys(c.AllowedChatIDs) }

func (c Config) PublicDict() map[string]any {
	return map[string]any{
		"lark_cli":               c.LarkCLI,
		"default_chat_id":        c.DefaultChatID,
		"allowed_chat_ids":       c.AllowedChatList(),
		"default_folder_token":   c.DefaultFolderToken,
		"allowed_folder_tokens":  sortedKeys(c.AllowedFolderTokens),
		"timeout_seconds":        c.TimeoutSeconds,
		"state_db":               c.StateDB,
		"bot_open_id":            c.BotOpenID,
		"default_lookback_hours": c.DefaultLookbackHours,
		"web_auto_start":         c.WebAutoStart,
		"web_addr":               c.WebAddr,
	}
}

func (c Config) ResolveChatID(chatID string) (string, error) {
	target := strings.TrimSpace(chatID)
	if target == "" {
		target = strings.TrimSpace(c.DefaultChatID)
	}
	if target == "" {
		return "", fmt.Errorf("缺少目标 chat_id：请传 chat_id，或配置 default_chat_id")
	}
	if !c.AllowedChatIDs[target] {
		return "", fmt.Errorf("目标 chat_id 不在白名单中: %s", target)
	}
	return target, nil
}

// ResolveReadChatIDs validates an optional chat_id and returns the search/read scope.
// When chat_id is empty, all whitelisted chats are searched.
func (c Config) ResolveReadChatIDs(chatID string) ([]string, error) {
	target := strings.TrimSpace(chatID)
	if target != "" {
		if !c.AllowedChatIDs[target] {
			return nil, fmt.Errorf("目标 chat_id 不在白名单中: %s", target)
		}
		return []string{target}, nil
	}
	ids := c.AllowedChatList()
	if len(ids) == 0 {
		return nil, fmt.Errorf("未配置 allowed_chat_ids，无法搜索消息")
	}
	return ids, nil
}

func (c Config) ResolveFolderToken(folderToken string) (string, error) {
	target := strings.TrimSpace(folderToken)
	if target == "" {
		target = strings.TrimSpace(c.DefaultFolderToken)
	}
	if target == "" {
		return "", nil
	}
	if !c.AllowedFolderTokens[target] {
		return "", fmt.Errorf("目标 folder_token 不在白名单中: %s", target)
	}
	return target, nil
}

func parseBool(raw string, fallback bool) bool {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return fallback
	}
	switch raw {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func parseBoolValue(raw any, fallback bool) bool {
	if raw == nil {
		return fallback
	}
	if b, ok := raw.(bool); ok {
		return b
	}
	return parseBool(fmt.Sprint(raw), fallback)
}

func parseStringList(raw any, field string) ([]string, error) {
	if raw == nil {
		return nil, nil
	}
	arr, ok := raw.([]any)
	if !ok {
		if strs, ok := raw.([]string); ok {
			out := make([]string, 0, len(strs))
			for _, v := range strs {
				if s := strings.TrimSpace(v); s != "" {
					out = append(out, s)
				}
			}
			return out, nil
		}
		return nil, fmt.Errorf("配置字段 %s 必须是数组", field)
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s := strings.TrimSpace(fmt.Sprint(item)); s != "" && s != "<nil>" {
			out = append(out, s)
		}
	}
	return out, nil
}

func envOr(data map[string]any, envKey, jsonKey, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	if v, ok := data[jsonKey]; ok && v != nil {
		if s := strings.TrimSpace(fmt.Sprint(v)); s != "" && s != "<nil>" {
			return s
		}
	}
	return fallback
}

func Load() (Config, error) {
	path := ConfigPath()
	data := map[string]any{}
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &data); err != nil {
			return Config{}, fmt.Errorf("无法读取配置文件 %s: %w", path, err)
		}
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("无法读取配置文件 %s: %w", path, err)
	}

	cfg := Config{
		LarkCLI:             envOr(data, "FEISHU_MCP_LARK_CLI", "lark_cli", "lark-cli"),
		AllowedChatIDs:      map[string]bool{},
		AllowedFolderTokens: map[string]bool{},
		StateDB:             expandHome(envOr(data, "FEISHU_MCP_STATE_DB", "state_db", DefaultStateDB)),
		BotOpenID:           envOr(data, "FEISHU_MCP_BOT_OPEN_ID", "bot_open_id", ""),
		WebAutoStart:        parseBool(os.Getenv("FEISHU_MCP_WEB_AUTO_START"), parseBoolValue(data["web_auto_start"], true)),
		WebAddr:             envOr(data, "FEISHU_MCP_WEB_ADDR", "web_addr", "127.0.0.1:17890"),
	}
	if strings.TrimSpace(cfg.WebAddr) == "" {
		cfg.WebAddr = "127.0.0.1:17890"
	}
	if cfg.LarkCLI == "" {
		return Config{}, fmt.Errorf("lark_cli 不能为空")
	}
	cfg.DefaultChatID = envOr(data, "FEISHU_MCP_DEFAULT_CHAT_ID", "default_chat_id", "")

	// Chat whitelist
	if rawEnv := strings.TrimSpace(os.Getenv("FEISHU_MCP_ALLOWED_CHAT_IDS")); rawEnv != "" {
		for _, item := range strings.Split(rawEnv, ",") {
			if s := strings.TrimSpace(item); s != "" {
				cfg.AllowedChatIDs[s] = true
			}
		}
	} else {
		list, err := parseStringList(data["allowed_chat_ids"], "allowed_chat_ids")
		if err != nil {
			return Config{}, err
		}
		for _, item := range list {
			cfg.AllowedChatIDs[item] = true
		}
	}
	if cfg.DefaultChatID != "" {
		cfg.AllowedChatIDs[cfg.DefaultChatID] = true
	}

	cfg.DefaultFolderToken = envOr(data, "FEISHU_MCP_DEFAULT_FOLDER_TOKEN", "default_folder_token", "")
	if rawEnv := strings.TrimSpace(os.Getenv("FEISHU_MCP_ALLOWED_FOLDER_TOKENS")); rawEnv != "" {
		for _, item := range strings.Split(rawEnv, ",") {
			if s := strings.TrimSpace(item); s != "" {
				cfg.AllowedFolderTokens[s] = true
			}
		}
	} else {
		list, err := parseStringList(data["allowed_folder_tokens"], "allowed_folder_tokens")
		if err != nil {
			return Config{}, err
		}
		for _, item := range list {
			cfg.AllowedFolderTokens[item] = true
		}
	}
	if cfg.DefaultFolderToken != "" {
		cfg.AllowedFolderTokens[cfg.DefaultFolderToken] = true
	}

	timeout := 60
	if raw, ok := data["timeout_seconds"]; ok && raw != nil {
		if s := strings.TrimSpace(fmt.Sprint(raw)); s != "" && s != "<nil>" {
			n, err := strconv.Atoi(s)
			if err != nil {
				return Config{}, fmt.Errorf("timeout_seconds 必须是整数")
			}
			timeout = n
		}
	}
	if timeout < 5 {
		timeout = 5
	}
	cfg.TimeoutSeconds = timeout

	lookback := 24
	if raw, ok := data["default_lookback_hours"]; ok && raw != nil {
		if s := strings.TrimSpace(fmt.Sprint(raw)); s != "" && s != "<nil>" {
			if n, err := strconv.Atoi(s); err == nil {
				lookback = n
			}
		}
	}
	if lookback < 1 {
		lookback = 1
	}
	cfg.DefaultLookbackHours = lookback
	return cfg, nil
}
