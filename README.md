# feishu-mcp

Local Go MCP server for Feishu (Lark) messaging, mention inbox, and cloud documents, backed by the official [`lark-cli`](https://github.com/larksuite/cli).

## Design

```text
Agent / OpenCode / Svelte dashboard
        ↓
feishu-mcp (Go binary: bot identity + allowlists + local SQLite inbox)
        ↓
lark-cli --as bot
        ↓
Feishu Open Platform
```

- Fixed bot identity (`--as bot`, tenant access token); no user OAuth flow.
- `lark-cli` owns credentials and token refresh (`~/.lark-cli/config.json`); this repo never stores `app_secret`.
- Only fixed `lark-cli` subcommands are wrapped; no arbitrary `lark-cli api` calls.
- Message search/read, sending, and docs are restricted to configured allowlists.
- Mentions are synced into a local SQLite inbox with cursors and handling state.

## Tools

| Tool | Purpose |
| --- | --- |
| `lark_status` | Bot identity, allowlist summary, unread count, last sync time |
| `send_message` | Send Markdown/text to an allowed chat |
| `reply_to_message` | Reply in thread; optionally mark tracked mention replied |
| `create_docx` | Create a Feishu docx from Markdown in an allowed folder |
| `append_docx_markdown` | Append Markdown to an existing docx |
| `search_messages` | Search whitelisted chats by keyword/sender/time |
| `sync_mentions` | Fetch `@bot` messages into local SQLite inbox (does not mark read) |
| `list_mentions` | List local inbox mentions (unread/newest first by default) |
| `get_thread` | Read a message and thread replies for context |
| `mark_mention` | Mark local mention `unread/read/replied/ignored` with note |

See [docs/inbox-architecture.md](docs/inbox-architecture.md) for the inbox design and Go/Svelte roadmap.

## Build and Install

Requires Go 1.26+ (or use the prebuilt binary) and `lark-cli`.

```bash
cd ~/src/feishu-mcp
go build -o ~/.local/bin/feishu-mcp ./cmd/feishu-mcp
# or: go install ./cmd/feishu-mcp
go test ./...
feishu-mcp check
```

`~/.local/bin/feishu-mcp` can be the Go binary directly; OpenCode config stays:

```bash
opencode mcp add feishu-mcp --global -- /home/soda/.local/bin/feishu-mcp
```

## Configuration

Copy `config.example.json` to `~/.config/feishu-mcp/config.json` (chmod 600):

```json
{
  "lark_cli": "lark-cli",
  "default_chat_id": "oc_xxxxxxxx",
  "allowed_chat_ids": ["oc_xxxxxxxx"],
  "default_folder_token": "fldcnxxxxxxxx",
  "allowed_folder_tokens": ["fldcnxxxxxxxx"],
  "timeout_seconds": 60,
  "state_db": "~/.local/share/feishu-mcp/state.db",
  "default_lookback_hours": 24,
  "bot_open_id": ""
}
```

Environment overrides: `FEISHU_MCP_CONFIG`, `FEISHU_MCP_LARK_CLI`, `FEISHU_MCP_DEFAULT_CHAT_ID`, `FEISHU_MCP_ALLOWED_CHAT_IDS`, `FEISHU_MCP_DEFAULT_FOLDER_TOKEN`, `FEISHU_MCP_ALLOWED_FOLDER_TOKENS`, `FEISHU_MCP_STATE_DB`, `FEISHU_MCP_BOT_OPEN_ID`.

## CLI

```bash
feishu-mcp                  # MCP stdio server (used by OpenCode)
feishu-mcp check            # Check config, lark-cli bot identity, state DB
feishu-mcp sync             # Fetch recent @bot mentions
feishu-mcp sync --chat-id oc_xxx --since 2026-12-28T00:00:00+08:00
feishu-mcp list             # List unread mentions from local inbox
feishu-mcp list --unread=false --status replied --limit 20
feishu-mcp web --addr 127.0.0.1:17890 --web-dir web/dist
```

## Local state

SQLite at `~/.local/share/feishu-mcp/state.db` (chmod 600) stores:

- `feishu_mentions`: fetched mentions + `unread/read/replied/ignored` state
- `feishu_cursors`: per-chat sync watermark (5-minute overlap on next sync)
- `feishu_outbound_actions`: idempotency/reply action records

## Web dashboard (Svelte 5 + Vite)

The Svelte dashboard is built into `internal/webassets/static` and embedded in the Go binary. `feishu-mcp web` serves the UI and API on `127.0.0.1:17890` by default:

```bash
feishu-mcp web
# open http://127.0.0.1:17890
```

Features: mention inbox, status filters, chat filter, search, thread context, mark read/ignored/unread, thread reply with optional auto mark replied, auto light/dark theme (follow OS by default, manual override available) and Chinese/English i18n (Chinese default).

Build frontend:

```bash
cd web && npm install && npm run build
# optional override for dev/custom assets: feishu-mcp web --web-dir web/dist
```

API endpoints:

- `GET /api/status`
- `GET /api/mentions`
- `POST /api/mentions/sync`
- `POST /api/mentions/:message_id/mark`
- `GET /api/mentions/:message_id/thread`
- `GET /api/search`
- `POST /api/reply`

Frontend source: `web/` (Svelte 5 + Vite + TypeScript); dev proxy `/api` -> `http://127.0.0.1:17890`.

## Tests

```bash
go test ./...
```

## Related docs

- [Inbox architecture & roadmap](docs/inbox-architecture.md)
- [Feishu bot setup](docs/feishu-bot-setup.md)
- AWC requirement bot: AWC `services/feishu/requirements_bot.py`
