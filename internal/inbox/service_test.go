package inbox

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/soda92/feishu-mcp/internal/config"
	"github.com/soda92/feishu-mcp/internal/state"
)

type fakeRunner struct {
	calls [][]string
	fn    func(args []string) (map[string]any, error)
}

func (f *fakeRunner) Run(_ context.Context, args []string, _ string, _ time.Duration) (map[string]any, error) {
	f.calls = append(f.calls, append([]string(nil), args...))
	return f.fn(args)
}

func testService(t *testing.T, fn func(args []string) (map[string]any, error)) (*Service, *fakeRunner) {
	t.Helper()
	cfg := config.Config{
		LarkCLI:              "lark-cli",
		DefaultChatID:        "oc_a",
		AllowedChatIDs:       map[string]bool{"oc_a": true, "oc_b": true},
		AllowedFolderTokens:  map[string]bool{"fld_a": true},
		DefaultFolderToken:   "fld_a",
		TimeoutSeconds:       30,
		StateDB:              filepath.Join(t.TempDir(), "state.db"),
		DefaultLookbackHours: 24,
	}
	store, err := state.Open(cfg.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	runner := &fakeRunner{fn: fn}
	svc := New(cfg, runner, store)
	fixed := time.Date(2026, 12, 28, 14, 0, 0, 0, time.UTC)
	svc.Now = func() time.Time { return fixed }
	return svc, runner
}

func searchPayload(msgs ...map[string]any) map[string]any {
	arr := make([]any, 0, len(msgs))
	for _, m := range msgs {
		arr = append(arr, m)
	}
	return map[string]any{"ok": true, "identity": "bot", "data": map[string]any{"messages": arr, "has_more": false}}
}

func msg(id, chat, created, text string) map[string]any {
	return map[string]any{
		"message_id": id, "chat_id": chat, "create_time": created, "content": text,
		"sender":    map[string]any{"id": "ou_u1", "name": "王佳勋", "sender_type": "user"},
		"mentions":  []any{map[string]any{"id": "cli_bot", "key": "@_user_1", "name": "AWC 知识助手"}},
		"thread_id": "omt_" + id,
	}
}

func hasArg(args []string, key, value string) bool {
	for i := 0; i < len(args)-1; i++ {
		if args[i] == key && args[i+1] == value {
			return true
		}
	}
	return false
}

func TestSyncMentionsCreatesInboxAndCursor(t *testing.T) {
	var startOnSecond string
	call := 0
	svc, runner := testService(t, func(args []string) (map[string]any, error) {
		call++
		if call == 2 {
			for i := range args {
				if args[i] == "--start" && i+1 < len(args) {
					startOnSecond = args[i+1]
				}
			}
		}
		return searchPayload(
			msg("om_1", "oc_a", "2026-12-28 10:54", "@AWC 知识助手 问题一"),
			msg("om_2", "oc_a", "2026-12-28 13:12", "@AWC 知识助手 问题二"),
			msg("om_bad", "oc_evil", "2026-12-28 13:13", "外部群"),
		), nil
	})
	ctx := context.Background()
	res, err := svc.SyncMentions(ctx, SyncInput{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Fetched != 2 || res.New != 2 || res.Unread != 2 || len(res.Items) != 2 {
		t.Fatalf("unexpected sync result: %+v", res)
	}
	if res.Items[0].MessageID != "om_2" {
		t.Fatalf("expected newest first, got %s", res.Items[0].MessageID)
	}
	args := runner.calls[0]
	if !hasArg(args, "--is-at-me", "--is-at-me") && !contains(args, "--is-at-me") {
		t.Fatalf("missing --is-at-me: %v", args)
	}
	if !contains(args, "--exclude-sender-type") || !hasArg(args, "--chat-id", "oc_a,oc_b") {
		t.Fatalf("unexpected args: %v", args)
	}
	if res.CursorTime == "" {
		t.Fatal("cursor should be set")
	}
	list, err := svc.ListMentions(ctx, ListInput{UnreadOnly: true})
	if err != nil || list.Count != 2 || list.Unread != 2 {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	// second sync dedupes and starts from cursor-overlap
	res2, err := svc.SyncMentions(ctx, SyncInput{})
	if err != nil {
		t.Fatal(err)
	}
	if res2.New != 0 || res2.Fetched != 2 || len(res2.Items) != 0 {
		t.Fatalf("second sync: %+v", res2)
	}
	if startOnSecond == "" {
		t.Fatal("second sync should pass --start")
	}
	firstTime, _ := time.Parse(time.RFC3339, res.CursorTime)
	secondTime, err := time.Parse(time.RFC3339, startOnSecond)
	if err != nil {
		t.Fatalf("bad start %q: %v", startOnSecond, err)
	}
	diff := firstTime.Sub(secondTime)
	if diff < 4*time.Minute || diff > 6*time.Minute {
		t.Fatalf("expected ~5m overlap, diff=%s", diff)
	}
}

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

func TestSearchMessagesWhitelistAndFilters(t *testing.T) {
	svc, runner := testService(t, func(args []string) (map[string]any, error) {
		return searchPayload(
			msg("om_1", "oc_a", "2026-12-28 10:54", "match"),
			msg("om_2", "oc_other", "2026-12-28 10:55", "not allowed"),
		), nil
	})
	res, err := svc.SearchMessages(context.Background(), SearchInput{Query: "问题", ChatID: "oc_a", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 1 || res.Messages[0].MessageID != "om_1" {
		t.Fatalf("search result: %+v", res)
	}
	args := runner.calls[0]
	if !hasArg(args, "--query", "问题") || !hasArg(args, "--chat-id", "oc_a") || !contains(args, "--as") {
		t.Fatalf("unexpected search args: %v", args)
	}
	if _, err := svc.SearchMessages(context.Background(), SearchInput{ChatID: "oc_blocked"}); err == nil {
		t.Fatal("expected whitelist error")
	}
}

func TestReplyMarksMentionRepliedAndRecordsIdempotency(t *testing.T) {
	svc, runner := testService(t, func(args []string) (map[string]any, error) {
		if contains(args, "+messages-reply") {
			return map[string]any{"ok": true, "identity": "bot", "data": map[string]any{"message_id": "om_reply"}}, nil
		}
		return map[string]any{"ok": true}, nil
	})
	ctx := context.Background()
	_, _, err := svc.Store.UpsertMentions([]state.Mention{
		{MessageID: "om_1", ChatID: "oc_a", CreateTime: "2026-12-28 10:54", CreateTimeMs: 1, TextMD: "q"},
	}, svc.Now())
	if err != nil {
		t.Fatal(err)
	}
	out, err := svc.ReplyToMessage(ctx, ReplyInput{
		MessageID: "om_1", Text: "原因和修复", Markdown: true, ReplyInThread: true,
		IdempotencyKey: "mention:om_1:reply", MarkMentionRead: true, MentionNote: "fixed",
	})
	if err != nil || replyResultID(out) != "om_reply" {
		t.Fatalf("reply out=%v err=%v", out, err)
	}
	args := runner.calls[0]
	if !contains(args, "--reply-in-thread") || !hasArg(args, "--idempotency-key", "mention:om_1:reply") {
		t.Fatalf("reply args: %v", args)
	}
	m, err := svc.Store.GetMention("om_1")
	if err != nil || m == nil || m.Status != "replied" || m.ReplyMessageID != "om_reply" || m.Note != "fixed" {
		t.Fatalf("mention after reply: %+v err=%v", m, err)
	}
}

func TestGetThreadFallsBackToMGet(t *testing.T) {
	svc, _ := testService(t, func(args []string) (map[string]any, error) {
		if contains(args, "+threads-messages-list") {
			return nil, errors.New("access denied for this bot operation")
		}
		return searchPayload(msg("om_1", "oc_a", "2026-12-28 10:54", "root")), nil
	})
	res, err := svc.GetThread(context.Background(), "om_1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 1 || !strings.Contains(res.Warning, "回退") {
		t.Fatalf("thread fallback: %+v", res)
	}
}
