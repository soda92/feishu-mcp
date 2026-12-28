// Package inbox implements Feishu message reading, mention inbox state, and replies.
package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/soda92/feishu-mcp/internal/config"
	"github.com/soda92/feishu-mcp/internal/larkcli"
	"github.com/soda92/feishu-mcp/internal/state"
)

type Service struct {
	Cfg    config.Config
	Runner larkcli.Runner
	Store  *state.Store
	Now    func() time.Time
}

func New(cfg config.Config, runner larkcli.Runner, store *state.Store) *Service {
	return &Service{Cfg: cfg, Runner: runner, Store: store, Now: time.Now}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) run(ctx context.Context, args []string, stdinText string) (map[string]any, error) {
	timeout := time.Duration(s.Cfg.TimeoutSeconds) * time.Second
	return s.Runner.Run(ctx, args, stdinText, timeout)
}

type MentionRef struct {
	ID   string `json:"id,omitempty"`
	Key  string `json:"key,omitempty"`
	Name string `json:"name,omitempty"`
}

type MessageView struct {
	MessageID    string         `json:"message_id"`
	ChatID       string         `json:"chat_id"`
	ThreadID     string         `json:"thread_id,omitempty"`
	RootID       string         `json:"root_id,omitempty"`
	SenderOpenID string         `json:"sender_open_id,omitempty"`
	SenderName   string         `json:"sender_name,omitempty"`
	SenderType   string         `json:"sender_type,omitempty"`
	MsgType      string         `json:"msg_type,omitempty"`
	CreateTime   string         `json:"create_time"`
	Text         string         `json:"text"`
	Mentions     []MentionRef   `json:"mentions,omitempty"`
	Deleted      bool           `json:"deleted,omitempty"`
	Updated      bool           `json:"updated,omitempty"`
	Raw          map[string]any `json:"-"`
}

func mapString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key]; ok && v != nil {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}

func contentText(raw map[string]any) string {
	v := raw["content"]
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return string(b)
}

func parseMentions(raw map[string]any) []MentionRef {
	list, _ := raw["mentions"].([]any)
	out := make([]MentionRef, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		ref := MentionRef{Key: mapString(m, "key"), Name: mapString(m, "name")}
		switch idv := m["id"].(type) {
		case string:
			ref.ID = strings.TrimSpace(idv)
		case map[string]any:
			ref.ID = mapString(idv, "open_id")
			if ref.ID == "" {
				ref.ID = mapString(idv, "id")
			}
		}
		out = append(out, ref)
	}
	return out
}

func parseCreateTime(raw string) (time.Time, int64) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, 0
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 {
		if n > 1_000_000_000_000 {
			return time.UnixMilli(n).In(time.Local), n
		}
		return time.Unix(n, 0).In(time.Local), n * 1000
	}
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t, t.UnixMilli()
		}
		if t, err := time.Parse(layout, raw); err == nil {
			return t, t.UnixMilli()
		}
	}
	return time.Time{}, 0
}

func truncateRunes(s string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(s) <= limit {
		return s
	}
	r := []rune(s)
	return string(r[:limit]) + "…"
}

func normalizeMessage(raw map[string]any) MessageView {
	sender, _ := raw["sender"].(map[string]any)
	senderID := mapString(sender, "id")
	if senderID == "" {
		senderID = mapString(sender, "open_id")
	}
	if senderID == "" {
		senderID = mapString(sender, "user_id")
	}
	text := contentText(raw)
	_, ms := parseCreateTime(mapString(raw, "create_time"))
	_ = ms
	return MessageView{
		MessageID:    mapString(raw, "message_id"),
		ChatID:       mapString(raw, "chat_id"),
		ThreadID:     mapString(raw, "thread_id"),
		RootID:       mapString(raw, "root_id"),
		SenderOpenID: senderID,
		SenderName:   mapString(sender, "name"),
		SenderType:   mapString(sender, "sender_type"),
		MsgType:      mapString(raw, "msg_type"),
		CreateTime:   mapString(raw, "create_time"),
		Text:         text,
		Mentions:     parseMentions(raw),
		Deleted:      boolVal(raw["deleted"]),
		Updated:      boolVal(raw["updated"]),
		Raw:          raw,
	}
}

func boolVal(v any) bool {
	b, _ := v.(bool)
	return b
}

func (m MessageView) toState() state.Mention {
	rawJSON, _ := json.Marshal(m.Raw)
	_, ms := parseCreateTime(m.CreateTime)
	return state.Mention{
		MessageID:    m.MessageID,
		ChatID:       m.ChatID,
		ThreadID:     m.ThreadID,
		RootID:       m.RootID,
		SenderOpenID: m.SenderOpenID,
		SenderName:   m.SenderName,
		CreateTime:   m.CreateTime,
		CreateTimeMs: ms,
		TextPreview:  truncateRunes(m.Text, 300),
		TextMD:       m.Text,
		RawJSON:      string(rawJSON),
	}
}

func extractMessages(payload map[string]any) []map[string]any {
	data, _ := payload["data"].(map[string]any)
	if data == nil {
		if m, ok := payload["messages"].([]any); ok {
			data = map[string]any{"messages": m}
		}
	}
	keys := []string{"messages", "items", "thread_messages"}
	for _, key := range keys {
		if arr, ok := data[key].([]any); ok {
			out := make([]map[string]any, 0, len(arr))
			for _, item := range arr {
				if m, ok := item.(map[string]any); ok {
					out = append(out, m)
				}
			}
			return out
		}
	}
	return nil
}

// Status is implemented in status.go.
type SendInput struct {
	Text           string
	ChatID         string
	Markdown       bool
	IdempotencyKey string
}

func (s *Service) sendArgs(text string, markdown bool) ([]string, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("text 不能为空")
	}
	if markdown {
		return []string{"--markdown", text}, nil
	}
	return []string{"--text", text}, nil
}

func (s *Service) SendMessage(ctx context.Context, in SendInput) (map[string]any, error) {
	chatID, err := s.Cfg.ResolveChatID(in.ChatID)
	if err != nil {
		return nil, err
	}
	contentArgs, err := s.sendArgs(in.Text, in.Markdown)
	if err != nil {
		return nil, err
	}
	args := []string{"im", "+messages-send", "--as", "bot", "--format", "json", "--chat-id", chatID}
	args = append(args, contentArgs...)
	if strings.TrimSpace(in.IdempotencyKey) != "" {
		args = append(args, "--idempotency-key", strings.TrimSpace(in.IdempotencyKey))
	}
	return s.run(ctx, args, "")
}

type ReplyInput struct {
	MessageID       string
	Text            string
	Markdown        bool
	ReplyInThread   bool
	IdempotencyKey  string
	MarkMentionRead bool
	MentionNote     string
}

func replyResultID(payload map[string]any) string {
	data, _ := payload["data"].(map[string]any)
	if data == nil {
		return mapString(payload, "message_id")
	}
	if v := mapString(data, "message_id"); v != "" {
		return v
	}
	if msg, ok := data["message"].(map[string]any); ok {
		return mapString(msg, "message_id")
	}
	return ""
}

func (s *Service) ReplyToMessage(ctx context.Context, in ReplyInput) (map[string]any, error) {
	mid := strings.TrimSpace(in.MessageID)
	if mid == "" {
		return nil, errors.New("message_id 不能为空")
	}
	contentArgs, err := s.sendArgs(in.Text, in.Markdown)
	if err != nil {
		return nil, err
	}
	args := []string{"im", "+messages-reply", "--as", "bot", "--format", "json", "--message-id", mid}
	args = append(args, contentArgs...)
	if in.ReplyInThread {
		args = append(args, "--reply-in-thread")
	}
	idem := strings.TrimSpace(in.IdempotencyKey)
	if idem != "" {
		args = append(args, "--idempotency-key", idem)
	}
	payload, err := s.run(ctx, args, "")
	if err != nil {
		return nil, err
	}
	resultID := replyResultID(payload)
	if idem != "" {
		_ = s.Store.RecordOutbound(idem, "reply", mid, resultID, s.now())
	}
	if in.MarkMentionRead && s.Store != nil {
		if existing, _ := s.Store.GetMention(mid); existing != nil {
			_, _ = s.Store.MarkMention(mid, "replied", in.MentionNote, resultID, s.now())
		}
	}
	return payload, nil
}

func (s *Service) CreateDocx(ctx context.Context, title, markdown, folderToken string) (map[string]any, error) {
	target, err := s.Cfg.ResolveFolderToken(folderToken)
	if err != nil {
		return nil, err
	}
	args := []string{"docs", "+create", "--as", "bot", "--title", title, "--doc-format", "markdown", "--content", "-"}
	if target != "" {
		args = append(args, "--parent-token", target)
	}
	return s.run(ctx, args, markdown)
}

func (s *Service) AppendDocxMarkdown(ctx context.Context, documentID, markdown string) (map[string]any, error) {
	documentID = strings.TrimSpace(documentID)
	if documentID == "" {
		return nil, errors.New("document_id 不能为空")
	}
	args := []string{"docs", "+update", "--as", "bot", "--doc", documentID, "--command", "append", "--doc-format", "markdown", "--content", "-"}
	return s.run(ctx, args, markdown)
}

type SearchInput struct {
	Query     string
	ChatID    string
	Sender    string
	Start     string
	End       string
	Limit     int
	PageAll   bool
	PageLimit int
}

type SearchResult struct {
	Messages  []MessageView `json:"messages"`
	Count     int           `json:"count"`
	HasMore   bool          `json:"has_more"`
	PageToken string        `json:"page_token,omitempty"`
}

func clampLimit(v, def, max int) int {
	if v <= 0 {
		return def
	}
	if v > max {
		return max
	}
	return v
}

func (s *Service) SearchMessages(ctx context.Context, in SearchInput) (SearchResult, error) {
	chats, err := s.Cfg.ResolveReadChatIDs(in.ChatID)
	if err != nil {
		return SearchResult{}, err
	}
	limit := clampLimit(in.Limit, 20, 200)
	pageSize := limit
	if pageSize > 50 {
		pageSize = 50
	}
	args := []string{"im", "+messages-search", "--as", "bot", "--format", "json",
		"--chat-id", strings.Join(chats, ","), "--page-size", strconv.Itoa(pageSize), "--no-reactions"}
	if strings.TrimSpace(in.Query) != "" {
		args = append(args, "--query", strings.TrimSpace(in.Query))
	}
	if strings.TrimSpace(in.Sender) != "" {
		args = append(args, "--sender", strings.TrimSpace(in.Sender))
	}
	if strings.TrimSpace(in.Start) != "" {
		args = append(args, "--start", strings.TrimSpace(in.Start))
	}
	if strings.TrimSpace(in.End) != "" {
		args = append(args, "--end", strings.TrimSpace(in.End))
	}
	if in.PageAll {
		args = append(args, "--page-all")
		if in.PageLimit > 0 {
			args = append(args, "--page-limit", strconv.Itoa(in.PageLimit))
		}
	}
	payload, err := s.run(ctx, args, "")
	if err != nil {
		return SearchResult{}, err
	}
	raws := extractMessages(payload)
	msgs := make([]MessageView, 0, len(raws))
	for _, raw := range raws {
		msg := normalizeMessage(raw)
		if msg.MessageID == "" {
			continue
		}
		if !s.Cfg.AllowedChatIDs[msg.ChatID] {
			continue
		}
		msgs = append(msgs, msg)
		if len(msgs) >= limit {
			break
		}
	}
	data, _ := payload["data"].(map[string]any)
	return SearchResult{
		Messages:  msgs,
		Count:     len(msgs),
		HasMore:   boolVal(data["has_more"]),
		PageToken: mapString(data, "page_token"),
	}, nil
}

type SyncInput struct {
	ChatID    string
	Since     string
	Limit     int
	PageLimit int
}

type SyncResult struct {
	Fetched    int             `json:"fetched"`
	New        int             `json:"new"`
	Updated    int             `json:"updated"`
	CursorTime string          `json:"cursor_time,omitempty"`
	Items      []state.Mention `json:"items"`
	Unread     int             `json:"unread_count"`
	ChatIDs    []string        `json:"chat_ids"`
	Warning    string          `json:"warning,omitempty"`
}

const cursorOverlap = 5 * time.Minute

func (s *Service) cursorKey(chatID string) string {
	if strings.TrimSpace(chatID) != "" {
		return strings.TrimSpace(chatID)
	}
	if len(s.Cfg.AllowedChatIDs) == 1 {
		for id := range s.Cfg.AllowedChatIDs {
			return id
		}
	}
	return "*"
}

func (s *Service) SyncMentions(ctx context.Context, in SyncInput) (SyncResult, error) {
	chats, err := s.Cfg.ResolveReadChatIDs(in.ChatID)
	if err != nil {
		return SyncResult{}, err
	}
	now := s.now()
	key := s.cursorKey(in.ChatID)
	start := strings.TrimSpace(in.Since)
	cursorTime := ""
	if start == "" {
		if cursor, _ := s.Store.GetCursor(key); cursor != nil && cursor.CursorTime != "" {
			if t, err := time.Parse(time.RFC3339, cursor.CursorTime); err == nil {
				start = t.Add(-cursorOverlap).In(time.Local).Format(time.RFC3339)
				cursorTime = cursor.CursorTime
			} else {
				start = cursor.CursorTime
				cursorTime = cursor.CursorTime
			}
		} else {
			lookback := s.Cfg.DefaultLookbackHours
			if lookback <= 0 {
				lookback = 24
			}
			start = now.Add(-time.Duration(lookback) * time.Hour).In(time.Local).Format(time.RFC3339)
		}
	}
	limit := clampLimit(in.Limit, 50, 200)
	pageLimit := in.PageLimit
	if pageLimit <= 0 {
		pageLimit = 3
	}
	if pageLimit > 40 {
		pageLimit = 40
	}
	args := []string{"im", "+messages-search", "--as", "bot", "--format", "json",
		"--is-at-me", "--chat-id", strings.Join(chats, ","), "--start", start,
		"--page-size", "50", "--page-all", "--page-limit", strconv.Itoa(pageLimit),
		"--no-reactions", "--exclude-sender-type", "bot"}
	payload, err := s.run(ctx, args, "")
	if err != nil {
		return SyncResult{}, err
	}
	raws := extractMessages(payload)
	views := make([]MessageView, 0, len(raws))
	for _, raw := range raws {
		msg := normalizeMessage(raw)
		if msg.MessageID == "" || msg.Deleted {
			continue
		}
		if !s.Cfg.AllowedChatIDs[msg.ChatID] {
			continue
		}
		views = append(views, msg)
	}
	sort.SliceStable(views, func(i, j int) bool {
		_, mi := parseCreateTime(views[i].CreateTime)
		_, mj := parseCreateTime(views[j].CreateTime)
		if mi == mj {
			return views[i].MessageID > views[j].MessageID
		}
		return mi > mj
	})

	existingMap := map[string]bool{}
	mentions := make([]state.Mention, 0, len(views))
	var maxMs int64
	var maxTime, maxID string
	for _, v := range views {
		if existing, _ := s.Store.GetMention(v.MessageID); existing != nil {
			existingMap[v.MessageID] = true
		}
		sm := v.toState()
		mentions = append(mentions, sm)
		if sm.CreateTimeMs > maxMs || (sm.CreateTimeMs == maxMs && sm.MessageID > maxID) {
			maxMs = sm.CreateTimeMs
			maxID = sm.MessageID
			if t, ms := parseCreateTime(sm.CreateTime); ms > 0 {
				maxTime = t.In(time.Local).Format(time.RFC3339)
			} else {
				maxTime = sm.CreateTime
			}
		}
	}
	inserted, updated, err := s.Store.UpsertMentions(mentions, now)
	if err != nil {
		return SyncResult{}, err
	}
	if maxID != "" {
		if err := s.Store.SetCursor(key, maxTime, maxID, now); err != nil {
			return SyncResult{}, err
		}
		cursorTime = maxTime
	}
	newItems := make([]state.Mention, 0, inserted)
	for _, m := range mentions {
		if !existingMap[m.MessageID] {
			newItems = append(newItems, m)
		}
	}
	if len(newItems) > limit {
		newItems = newItems[:limit]
	}
	unread, _ := s.Store.CountUnread(strings.TrimSpace(in.ChatID))
	return SyncResult{
		Fetched:    len(views),
		New:        inserted,
		Updated:    updated,
		CursorTime: cursorTime,
		Items:      newItems,
		Unread:     unread,
		ChatIDs:    chats,
	}, nil
}

type ListInput struct {
	ChatID     string
	UnreadOnly bool
	Status     string
	Limit      int
	OrderAsc   bool
}

type ListResult struct {
	Items      []state.Mention `json:"items"`
	Count      int             `json:"count"`
	Unread     int             `json:"unread_count"`
	LastSyncAt string          `json:"last_sync_at,omitempty"`
}

func (s *Service) ListMentions(ctx context.Context, in ListInput) (ListResult, error) {
	if strings.TrimSpace(in.ChatID) != "" {
		if _, err := s.Cfg.ResolveChatID(in.ChatID); err != nil {
			return ListResult{}, err
		}
	}
	items, err := s.Store.ListMentions(state.ListFilter{
		ChatID: in.ChatID, UnreadOnly: in.UnreadOnly, Status: in.Status,
		Limit: in.Limit, OrderAsc: in.OrderAsc,
	})
	if err != nil {
		return ListResult{}, err
	}
	unread, err := s.Store.CountUnread(strings.TrimSpace(in.ChatID))
	if err != nil {
		return ListResult{}, err
	}
	key := s.cursorKey(in.ChatID)
	return ListResult{
		Items: items, Count: len(items), Unread: unread,
		LastSyncAt: s.Store.LastSyncAt(key),
	}, nil
}

type MarkInput struct {
	MessageID      string
	Status         string
	Note           string
	ReplyMessageID string
}

func (s *Service) MarkMention(ctx context.Context, in MarkInput) (*state.Mention, error) {
	if strings.TrimSpace(in.MessageID) == "" {
		return nil, errors.New("message_id 不能为空")
	}
	if strings.TrimSpace(in.Status) == "" {
		in.Status = "read"
	}
	return s.Store.MarkMention(strings.TrimSpace(in.MessageID), in.Status, in.Note, in.ReplyMessageID, s.now())
}

type ThreadResult struct {
	MessageID string         `json:"message_id"`
	ThreadID  string         `json:"thread_id,omitempty"`
	Messages  []MessageView  `json:"messages"`
	Mention   *state.Mention `json:"mention,omitempty"`
	Warning   string         `json:"warning,omitempty"`
}

func (s *Service) GetThread(ctx context.Context, messageID string, limit int) (ThreadResult, error) {
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return ThreadResult{}, errors.New("message_id 不能为空")
	}
	limit = clampLimit(limit, 50, 100)
	local, _ := s.Store.GetMention(messageID)
	threadID := ""
	if local != nil {
		threadID = local.ThreadID
	}
	threadArg := threadID
	if threadArg == "" {
		threadArg = messageID
	}
	args := []string{"im", "+threads-messages-list", "--as", "bot", "--format", "json",
		"--thread", threadArg, "--order", "asc", "--page-size", strconv.Itoa(min(limit, 50)), "--no-reactions"}
	payload, err := s.run(ctx, args, "")
	if err == nil {
		raws := extractMessages(payload)
		out := make([]MessageView, 0, len(raws))
		for _, raw := range raws {
			msg := normalizeMessage(raw)
			if msg.MessageID == "" {
				continue
			}
			if msg.ChatID != "" && !s.Cfg.AllowedChatIDs[msg.ChatID] {
				continue
			}
			if msg.ThreadID == "" && threadArg != "" {
				msg.ThreadID = threadArg
			}
			out = append(out, msg)
			if len(out) >= limit {
				break
			}
		}
		return ThreadResult{MessageID: messageID, ThreadID: threadID, Messages: out, Mention: local}, nil
	}
	// Fallback: bot may lack thread read scope; at least return the root message.
	mgetArgs := []string{"im", "+messages-mget", "--as", "bot", "--format", "json",
		"--message-ids", messageID, "--no-reactions"}
	mgetPayload, mgetErr := s.run(ctx, mgetArgs, "")
	if mgetErr != nil {
		return ThreadResult{}, fmt.Errorf("读取话题失败: %v; 读取消息也失败: %v", err, mgetErr)
	}
	msgs := make([]MessageView, 0)
	for _, raw := range extractMessages(mgetPayload) {
		msg := normalizeMessage(raw)
		if msg.MessageID == "" {
			continue
		}
		if msg.ChatID != "" && !s.Cfg.AllowedChatIDs[msg.ChatID] {
			continue
		}
		msgs = append(msgs, msg)
		if msg.ThreadID != "" && threadID == "" {
			threadID = msg.ThreadID
		}
	}
	return ThreadResult{
		MessageID: messageID,
		ThreadID:  threadID,
		Messages:  msgs,
		Mention:   local,
		Warning:   "thread replies 读取失败，已回退为单条消息: " + err.Error(),
	}, nil
}

type StatusResult map[string]any

func (s *Service) Status(ctx context.Context) (StatusResult, error) {
	whoami, whoErr := s.run(ctx, []string{"whoami"}, "")
	unread, _ := s.Store.CountUnread("")
	lastSync := s.Store.LastSyncAt("*")
	if lastSync == "" {
		for _, id := range s.Cfg.AllowedChatList() {
			if t := s.Store.LastSyncAt(id); t > lastSync {
				lastSync = t
			}
		}
	}
	out := StatusResult{
		"config":       s.Cfg.PublicDict(),
		"unread_count": unread,
		"last_sync_at": lastSync,
		"state_db":     s.Store.Path,
	}
	if s.Cfg.WebAutoStart && s.Cfg.WebAddr != "" {
		out["web_url"] = "http://" + s.Cfg.WebAddr
	}
	if whoErr != nil {
		out["lark_cli"] = map[string]any{"available": false, "message": whoErr.Error()}
	} else {
		identity := mapString(whoami, "identity")
		if identity == "" {
			identity = mapString(whoami, "defaultAs")
		}
		out["lark_cli"] = map[string]any{
			"identity":     identity,
			"available":    whoami["available"],
			"token_status": whoami["tokenStatus"],
			"message":      whoami["message"],
			"profile":      whoami["profile"],
		}
	}
	return out, nil
}
