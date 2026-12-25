# feishu-mcp

Local stdio MCP server for Feishu (Lark) messaging and cloud documents.

Planned capabilities:

- Send messages to a group / topic
- Reply to a message (keeps topic context)
- Create / append Feishu docx documents from Markdown
- Share/link documents back into a task thread

This repository uses **bot identity** (`tenant_access_token`) rather than send-as-user OAuth:

- Stable for local MCP / automation
- No user OAuth refresh token flow
- Appears as a bot in Feishu chats

## Setup

1. Follow [docs/feishu-bot-setup.md](docs/feishu-bot-setup.md) to create the `AWC 知识助手` bot and grant permissions.
2. Create `~/.config/feishu-mcp/config.json` from `config.example.json` (permissions `600`):

```bash
mkdir -p ~/.config/feishu-mcp
chmod 700 ~/.config/feishu-mcp
cp config.example.json ~/.config/feishu-mcp/config.json
chmod 600 ~/.config/feishu-mcp/config.json
```

3. Edit the config with `app_id`, `app_secret`, `default_chat_id`, `default_folder_token`, and `doc_domain`.

Environment variables can override config values:

- `FEISHU_MCP_CONFIG`
- `FEISHU_APP_ID`
- `FEISHU_APP_SECRET`
- `FEISHU_DEFAULT_CHAT_ID`
- `FEISHU_DEFAULT_FOLDER_TOKEN`

## Related plan

- AWC MCP + Feishu MCP + postmortem doc plan: `~/Documents/awc-mcp-feishu-plan.md`
- AWC requirement bot (inbound topic group bot): AWC `services/feishu/requirements_bot.py`
