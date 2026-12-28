// Package larkcli executes the official lark-cli binary and parses JSON output.
package larkcli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/soda92/feishu-mcp/internal/config"
)

type Error struct {
	Message string
	Subtype string
	Hint    string
	Exit    int
}

func (e *Error) Error() string {
	parts := []string{e.Message}
	if e.Subtype != "" {
		parts = append(parts, "type="+e.Subtype)
	}
	if e.Hint != "" {
		parts = append(parts, "hint="+e.Hint)
	}
	return strings.Join(parts, "; ")
}

type Runner interface {
	Run(ctx context.Context, args []string, stdinText string, timeout time.Duration) (map[string]any, error)
}

type Client struct {
	Config config.Config
}

func New(cfg config.Config) *Client { return &Client{Config: cfg} }

func baseEnv() []string {
	env := os.Environ()
	hasUpdate := false
	hasSkills := false
	for _, item := range env {
		if strings.HasPrefix(item, "LARKSUITE_CLI_NO_UPDATE_NOTIFIER=") {
			hasUpdate = true
		}
		if strings.HasPrefix(item, "LARKSUITE_CLI_NO_SKILLS_NOTIFIER=") {
			hasSkills = true
		}
	}
	if !hasUpdate {
		env = append(env, "LARKSUITE_CLI_NO_UPDATE_NOTIFIER=1")
	}
	if !hasSkills {
		env = append(env, "LARKSUITE_CLI_NO_SKILLS_NOTIFIER=1")
	}
	return env
}

func (c *Client) Run(ctx context.Context, args []string, stdinText string, timeout time.Duration) (map[string]any, error) {
	if timeout <= 0 {
		timeout = time.Duration(c.Config.TimeoutSeconds) * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, c.Config.LarkCLI, args...)
	cmd.Env = baseEnv()
	if stdinText != "" {
		cmd.Stdin = strings.NewReader(stdinText)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	out := strings.TrimSpace(stdout.String())
	var payload map[string]any
	if out != "" {
		_ = json.Unmarshal([]byte(out), &payload)
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		label := strings.Join(args[:min(3, len(args))], " ")
		return nil, fmt.Errorf("lark-cli 执行超时: %s", label)
	}
	if payload == nil {
		if err != nil {
			var execErr *exec.Error
			if errors.As(err, &execErr) && errors.Is(execErr.Err, exec.ErrNotFound) {
				return nil, fmt.Errorf("找不到 lark-cli 可执行文件: %s；请先安装 `npx @larksuite/cli@latest install` 或配置 lark_cli", c.Config.LarkCLI)
			}
		}
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = out
		}
		if len(detail) > 1000 {
			detail = detail[:1000]
		}
		exitCode := -1
		if cmd.ProcessState != nil {
			exitCode = cmd.ProcessState.ExitCode()
		}
		return nil, fmt.Errorf("lark-cli 返回非 JSON（exit=%d）: %s", exitCode, detail)
	}

	okVal, hasOK := payload["ok"]
	succeeded := false
	if hasOK {
		if b, ok := okVal.(bool); ok && b {
			succeeded = true
		}
	} else {
		_, hasErr := payload["error"]
		exitCode := 0
		if cmd.ProcessState != nil {
			exitCode = cmd.ProcessState.ExitCode()
		}
		if !hasErr && exitCode == 0 {
			succeeded = true
		}
	}
	if !succeeded {
		msg := "未知错误"
		subtype, hint := "", ""
		if rawErr, ok := payload["error"].(map[string]any); ok {
			if s, ok := rawErr["message"].(string); ok && s != "" {
				msg = s
			}
			if s, ok := rawErr["subtype"].(string); ok {
				subtype = s
			} else if s, ok := rawErr["type"].(string); ok {
				subtype = s
			}
			if s, ok := rawErr["hint"].(string); ok {
				hint = s
			}
		} else if s, ok := payload["message"].(string); ok && s != "" {
			msg = s
		}
		exitCode := -1
		if cmd.ProcessState != nil {
			exitCode = cmd.ProcessState.ExitCode()
		}
		return nil, &Error{Message: msg, Subtype: subtype, Hint: hint, Exit: exitCode}
	}
	return payload, nil
}
