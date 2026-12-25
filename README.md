# feishu-mcp

Local stdio MCP server for Feishu (Lark) messaging and cloud documents, backed by the official [`lark-cli`](https://github.com/larksuite/cli).

## Design

```text
Agent / OpenCode
      ↓
feishu-mcp (fixed bot identity + allowlist guardrails)
      ↓
lark-cli --as bot
      ↓
Feishu Open Platform
```

- Uses **bot identity** (`--as bot`, tenant access token); no user OAuth flow.
- `lark-cli` owns credentials and token refresh (`~/.lark-cli/config.json`), so this repo never stores `app_secret`.
- `feishu-mcp` only stores target allowlists / defaults and wraps a small fixed command surface.
- Does not expose arbitrary `lark-cli api` calls.

## Tools

| Tool | lark-cli command | Purpose |
| --- | --- | --- |
| `lark_status` | `lark-cli whoami` | Check bot identity and show config whitelist summary |
| `send_message` | `lark-cli im +messages-send` | Send Markdown/text to an allowed chat |
| `reply_to_message` | `lark-cli im +messages-reply` | Reply to a message in topic/thread context |
| `create_docx` | `lark-cli docs +create` | Create a Feishu docx from Markdown in an allowed folder |
| `append_docx_markdown` | `lark-cli docs +update --command append` | Append Markdown to an existing docx |

## Setup

### 1. Install lark-cli

```bash
npx @larksuite/cli@latest install
lark-cli --version
```

### 2. Create / configure the Feishu bot

Follow [docs/feishu-bot-setup.md](docs/feishu-bot-setup.md) to create the `AWC 知识助手` app, enable bot capability, publish it, add it to the target group, and add it as a collaborator of the target Drive folder.

Configure lark-cli with the app credentials (secret via stdin, never in shell history):

```bash
read -rsp "App Secret: " LARK_APP_SECRET; echo
printf '%s\n' "$LARK_APP_SECRET" | lark-cli config init \
  --app-id cli_xxxxxxxx \
  --app-secret-stdin \
  --brand feishu
unset LARK_APP_SECRET
```

Alternatively create a new app through the browser flow:

```bash
lark-cli config init --new
```

Check bot identity (bot identity only needs appId + appSecret; no `auth login`):

```bash
lark-cli whoami
```

### 3. Configure feishu-mcp allowlists

Copy `config.example.json` to `~/.config/feishu-mcp/config.json` (permissions `600`):

```bash
mkdir -p ~/.config/feishu-mcp
chmod 700 ~/.config/feishu-mcp
cp config.example.json ~/.config/feishu-mcp/config.json
chmod 600 ~/.config/feishu-mcp/config.json
```

Example:

```json
{
  "lark_cli": "lark-cli",
  "default_chat_id": "oc_1e915868869094d644b9573af350b7df",
  "allowed_chat_ids": ["oc_1e915868869094d644b9573af350b7df"],
  "default_folder_token": "fldcnxxxxxxxx",
  "allowed_folder_tokens": ["fldcnxxxxxxxx"],
  "timeout_seconds": 60
}
```

Environment overrides:

- `FEISHU_MCP_CONFIG`
- `FEISHU_MCP_LARK_CLI`
- `FEISHU_MCP_DEFAULT_CHAT_ID`
- `FEISHU_MCP_ALLOWED_CHAT_IDS` (comma-separated)
- `FEISHU_MCP_DEFAULT_FOLDER_TOKEN`
- `FEISHU_MCP_ALLOWED_FOLDER_TOKENS` (comma-separated)

### 4. Install and check

```bash
cd ~/src/feishu-mcp
uv sync
uv tool install --editable .

feishu-mcp check
```

### 5. Dry-run / real verification

```bash
# Validate request shape without sending
lark-cli im +messages-send --as bot \
  --chat-id oc_xxx --markdown "AWC test" --dry-run

printf '# Postmortem\n\n- item\n' | lark-cli docs +create --as bot \
  --title "Postmortem dry-run" --doc-format markdown --content - --dry-run
```

After confirming the target chat/folder, run a real test from the group/folder owner
(e.g. send one message, create one docx, then delete the test message/doc).

## Install into OpenCode

```bash
opencode mcp add feishu-mcp --global -- /home/soda/.local/bin/feishu-mcp
opencode mcp list
```

## Tests

```bash
uv run pytest
```

## Related plan

- AWC MCP + Feishu MCP + postmortem doc plan: `~/Documents/awc-mcp-feishu-plan.md`
- AWC requirement bot (inbound topic group bot): AWC `services/feishu/requirements_bot.py`
- Official lark-cli: https://github.com/larksuite/cli
