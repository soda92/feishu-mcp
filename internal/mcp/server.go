// Package mcpserver registers feishu-mcp tools on the official Go MCP SDK.
package mcpserver

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/soda92/feishu-mcp/internal/inbox"
)

const Version = "0.2.0"

type emptyInput struct{}

type SendMessageInput struct {
	Text           string `json:"text" jsonschema:"message content"`
	ChatID         string `json:"chat_id,omitempty" jsonschema:"target chat id; defaults to default_chat_id and must be whitelisted"`
	Markdown       *bool  `json:"markdown,omitempty" jsonschema:"use markdown rendering (default true)"`
	IdempotencyKey string `json:"idempotency_key,omitempty" jsonschema:"optional idempotency key"`
}

type ReplyMessageInput struct {
	MessageID       string `json:"message_id" jsonschema:"message id to reply to"`
	Text            string `json:"text" jsonschema:"reply content"`
	Markdown        *bool  `json:"markdown,omitempty" jsonschema:"use markdown rendering (default true)"`
	ReplyInThread   *bool  `json:"reply_in_thread,omitempty" jsonschema:"keep replies in thread context (default true)"`
	IdempotencyKey  string `json:"idempotency_key,omitempty" jsonschema:"optional idempotency key"`
	MarkMentionRead *bool  `json:"mark_mention_read,omitempty" jsonschema:"if tracked in local inbox, mark mention replied (default false)"`
	MentionNote     string `json:"mention_note,omitempty" jsonschema:"optional note stored when marking mention replied"`
}

type CreateDocxInput struct {
	Title       string `json:"title" jsonschema:"document title"`
	Markdown    string `json:"markdown" jsonschema:"Markdown content"`
	FolderToken string `json:"folder_token,omitempty" jsonschema:"target folder token; defaults to default_folder_token and must be whitelisted"`
}

type AppendDocxInput struct {
	DocumentID string `json:"document_id" jsonschema:"existing document id"`
	Markdown   string `json:"markdown" jsonschema:"Markdown to append"`
}

type SearchMessagesInput struct {
	Query     string `json:"query,omitempty" jsonschema:"search keyword"`
	ChatID    string `json:"chat_id,omitempty" jsonschema:"chat id to search; defaults to all whitelisted chats"`
	Sender    string `json:"sender,omitempty" jsonschema:"sender open_id(s), comma-separated"`
	Start     string `json:"start,omitempty" jsonschema:"start time ISO 8601 with timezone offset"`
	End       string `json:"end,omitempty" jsonschema:"end time ISO 8601 with timezone offset"`
	Limit     int    `json:"limit,omitempty" jsonschema:"max results (default 20, max 200)"`
	PageAll   bool   `json:"page_all,omitempty" jsonschema:"auto-paginate search results"`
	PageLimit int    `json:"page_limit,omitempty" jsonschema:"max pages when page_all is true"`
}

type SyncMentionsInput struct {
	ChatID    string `json:"chat_id,omitempty" jsonschema:"chat id to sync; defaults to all whitelisted chats"`
	Since     string `json:"since,omitempty" jsonschema:"override start time (ISO 8601 with timezone offset)"`
	Limit     int    `json:"limit,omitempty" jsonschema:"max new items returned (default 50, max 200)"`
	PageLimit int    `json:"page_limit,omitempty" jsonschema:"max search pages to fetch (default 3, max 40)"`
}

type ListMentionsInput struct {
	ChatID     string `json:"chat_id,omitempty" jsonschema:"filter by chat id"`
	UnreadOnly *bool  `json:"unread_only,omitempty" jsonschema:"only unread mentions (default true)"`
	Status     string `json:"status,omitempty" jsonschema:"status filter when unread_only is false: unread/read/replied/ignored"`
	Limit      int    `json:"limit,omitempty" jsonschema:"max items (default 20, max 200)"`
	Order      string `json:"order,omitempty" jsonschema:"sort order newest first desc (default) or asc"`
}

type GetThreadInput struct {
	MessageID string `json:"message_id" jsonschema:"message or thread id"`
	Limit     int    `json:"limit,omitempty" jsonschema:"max messages (default 50, max 100)"`
}

type MarkMentionInput struct {
	MessageID      string `json:"message_id" jsonschema:"tracked mention message id"`
	Status         string `json:"status,omitempty" jsonschema:"unread/read/replied/ignored (default read)"`
	Note           string `json:"note,omitempty" jsonschema:"optional handling note"`
	ReplyMessageID string `json:"reply_message_id,omitempty" jsonschema:"reply message id when status=replied"`
}

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func NewServer(svc *inbox.Service) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "feishu-mcp", Version: Version}, &mcp.ServerOptions{
		Instructions: "Bot-identity Feishu tools backed by lark-cli. Prefer sync_mentions -> list_mentions -> " +
			"get_thread -> reply_to_message/mark_mention. Search discipline: use list_mentions/local inbox first; " +
			"call search_messages only when the local inbox is insufficient, with a single bounded query using " +
			"chat_id/start/end/limit; do NOT run repeated, redundant, or fan-out keyword searches, and do NOT " +
			"re-run the same search within a task. get_thread already falls back to mget on permission errors; " +
			"do not retry it in a loop. All calls force --as bot and only target configured chat/folder " +
			"whitelists; search/sync are limited to whitelisted chats.",
	})

	mcp.AddTool(server, &mcp.Tool{Name: "lark_status", Description: "Show configured whitelist summary, current lark-cli bot identity, and local inbox unread state."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.Status(ctx)
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "send_message", Description: "Send a message to an allowed Feishu group chat as the bot. chat_id defaults to default_chat_id and must be whitelisted."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in SendMessageInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.SendMessage(ctx, inbox.SendInput{
				Text: in.Text, ChatID: in.ChatID, Markdown: boolOr(in.Markdown, true),
				IdempotencyKey: in.IdempotencyKey,
			})
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "reply_to_message", Description: "Reply to a Feishu message, keeping topic/thread context. Optionally records the tracked mention as replied."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in ReplyMessageInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.ReplyToMessage(ctx, inbox.ReplyInput{
				MessageID: strings.TrimSpace(in.MessageID), Text: in.Text,
				Markdown: boolOr(in.Markdown, true), ReplyInThread: boolOr(in.ReplyInThread, true),
				IdempotencyKey: in.IdempotencyKey, MarkMentionRead: boolOr(in.MarkMentionRead, false),
				MentionNote: in.MentionNote,
			})
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "create_docx", Description: "Create a Feishu docx from Markdown as the bot. Folder defaults to default_folder_token and must be whitelisted."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreateDocxInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.CreateDocx(ctx, in.Title, in.Markdown, in.FolderToken)
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "append_docx_markdown", Description: "Append Markdown content to the end of an existing Feishu document."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in AppendDocxInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.AppendDocxMarkdown(ctx, in.DocumentID, in.Markdown)
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "search_messages", Description: "Search messages in whitelisted chats with keyword/sender/time filters. Use sparingly: make at most one bounded search per need (prefer chat_id + start/end + limit) and do not repeat the same query or fan out multiple keyword variants."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in SearchMessagesInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.SearchMessages(ctx, inbox.SearchInput{
				Query: in.Query, ChatID: in.ChatID, Sender: in.Sender, Start: in.Start, End: in.End,
				Limit: in.Limit, PageAll: in.PageAll, PageLimit: in.PageLimit,
			})
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "sync_mentions", Description: "Fetch recent @bot messages from whitelisted chats into the local SQLite mention inbox. Does not mark them read. Call once per check, then use list_mentions; avoid repeated sync loops."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in SyncMentionsInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.SyncMentions(ctx, inbox.SyncInput{
				ChatID: in.ChatID, Since: in.Since, Limit: in.Limit, PageLimit: in.PageLimit,
			})
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "list_mentions", Description: "List mentions from the local inbox (unread first by default, newest first). Prefer this over remote search_messages for task triage."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in ListMentionsInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.ListMentions(ctx, inbox.ListInput{
				ChatID: in.ChatID, UnreadOnly: boolOr(in.UnreadOnly, true), Status: in.Status,
				Limit: in.Limit, OrderAsc: strings.EqualFold(in.Order, "asc"),
			})
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "get_thread", Description: "Get a message and its thread replies for context. Falls back to messages-mget with a warning when the bot lacks thread-list permission; do not retry repeatedly."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in GetThreadInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.GetThread(ctx, in.MessageID, in.Limit)
			return nil, out, err
		})

	mcp.AddTool(server, &mcp.Tool{Name: "mark_mention", Description: "Record local handling state for a tracked mention: unread/read/replied/ignored."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in MarkMentionInput) (*mcp.CallToolResult, any, error) {
			out, err := svc.MarkMention(ctx, inbox.MarkInput{
				MessageID: in.MessageID, Status: in.Status, Note: in.Note, ReplyMessageID: in.ReplyMessageID,
			})
			return nil, out, err
		})

	return server
}
