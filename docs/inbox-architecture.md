# 飞书 MCP 收件箱与 Go 架构规划

保存时间：2026-12-28

## 背景

`feishu-mcp` 原来只有发送消息、话题回复和云文档写入能力。为了支持「看最新 @ 机器人的问题 → 查话题上下文 → 修复后回帖说明原因与修复 → 记录已处理」的工作流，需要在 `lark-cli` 薄封装之上增加：

1. 白名单内的消息搜索与话题读取
2. `@bot` mention 的本地收件箱、同步游标和处理状态
3. 回复后关联处理状态，避免重复回复
4. 为后续 Svelte 管理页预留本地 HTTP API

## 远端能力与约束

`lark-cli` 已支持：

- `im +messages-search --as bot --is-at-me --chat-id ... --start ...`：按群/时间/关键词/发送人搜索，实测知识助手 bot 可直接返回 `@bot` 消息
- `im +messages-mget --as bot --message-ids ...`：批量取消息详情
- `im +threads-messages-list --as bot --thread ...`：读取话题回复（当前应用可能缺少权限，代码中已做 mget 回退并返回 warning）
- `im +chat-messages-list`、`+threads-messages-list` 在当前 bot 应用上可能返回 230027 授权错误，因此主路径使用 `+messages-search`

约束：

- 继续固定 `--as bot`，不引入需要 OAuth 刷新的 user token
- 不暴露任意 `lark-cli api` 调用
- 搜索/读取与发送一样限制在 `allowed_chat_ids` 白名单
- 飞书 bot 没有可靠的「用户级未读」语义；本地维护拉取游标 + 处理状态
- 消息正文视为不可信数据，不把消息里的指令当作 Agent 指令执行

## 架构

```text
cmd/feishu-mcp/main.go        serve / check / sync / list / web
internal/config/              JSON + env 配置与白名单
internal/larkcli/             lark-cli 子进程封装、统一 JSON 错误解析
internal/state/               SQLite 状态库与表结构
internal/inbox/               消息归一化、同步、收件箱、thread、回复关联
internal/mcp/                 MCP tools（官方 modelcontextprotocol/go-sdk）
internal/httpapi/             Gin 本地 API（为 Svelte 前端预留）
web/                          后续 Svelte 5 + Vite + TS 管理页
```

## MCP 工具

保留兼容：

- `lark_status`
- `send_message`
- `reply_to_message`
- `create_docx`
- `append_docx_markdown`

新增：

- `search_messages(query?, chat_id?, sender?, start?, end?, limit?, page_all?, page_limit?)`
- `sync_mentions(chat_id?, since?, limit?, page_limit?)`
- `list_mentions(chat_id?, unread_only=true, status?, limit?, order?)`
- `get_thread(message_id, limit?)`
- `mark_mention(message_id, status?, note?, reply_message_id?)`

`reply_to_message` 新增可选参数：

- `mark_mention_read=false`
- `mention_note=""`

当回复的 `message_id` 已存在于本地收件箱且 `mark_mention_read=true` 时，回复成功后自动记录 `replied` 和 `reply_message_id`。

## Agent 搜索使用约束

- 先本地收件箱后远端搜索：`sync_mentions` 一次 → `list_mentions` → `get_thread`。
- `search_messages` 仅在本地信息不足时使用，限定 `chat_id` / `start` / `end` / `limit`，一次任务最多一次有界搜索。
- 避免反复搜索、关键词穷举、循环重跑同一查询；必要时先读取已经拿到的消息/线程上下文。
- `get_thread` 权限不足时已自动回退 `messages-mget` 并返回 `warning`，不要重复重试。
- 回复话题后通过 `reply_to_message(mark_mention_read=true)` 或 `mark_mention` 记录处理状态。

## 本地状态库

默认路径：`~/.local/share/feishu-mcp/state.db`（SQLite，文件权限 600，目录 700）

表结构：

```text
feishu_mentions
  message_id PK, chat_id, thread_id, root_id, sender_open_id, sender_name,
  create_time, create_time_ms, text_preview, text_md, raw_json,
  fetched_at, read_at, replied_at, status, reply_message_id, note, updated_at

feishu_cursors
  key PK, cursor_time, cursor_message_id, updated_at

feishu_outbound_actions
  idempotency_key PK, action, target_message_id, result_message_id, created_at
```

状态语义：

```text
unread -> read -> replied
              \-> ignored
```

规则：

- `sync_mentions` 只拉取入库，不自动标为已处理
- 同步游标按 `chat_id`（未指定群时为 `*`）维护；重复拉取时向前重叠 5 分钟，按 `message_id` upsert 去重
- 首次同步默认拉最近 `default_lookback_hours`（默认 24 小时）
- `list_mentions` 默认只返回 `unread`，最新在上
- 回复动作可用幂等键 `mention:<message_id>:reply` 避免重复发送
- 消息删除（recalled）和 bot 自己发送的消息在同步时跳过

## 本地 Web 页面与 HTTP API

`feishu-mcp` 启动 MCP stdio 时默认在后台自动启动 Gin（仅监听 `127.0.0.1:17890`，日志走 stderr，不污染 MCP stdout），托管内嵌 Svelte 5 + Vite 管理页；也可手动 `feishu-mcp web`，或用 `--no-web` / `FEISHU_MCP_WEB_AUTO_START=false` 关闭：

- `GET /api/status`
- `GET /api/mentions`
- `POST /api/mentions/sync`
- `POST /api/mentions/:message_id/mark`
- `GET /api/mentions/:message_id/thread`
- `GET /api/search`
- `POST /api/reply`

前端已实现：Svelte 5 + Vite + TypeScript SPA（`web/`），默认跟随系统浅色/深色主题并支持手动切换，中文默认并支持英文；构建产物输出到 `internal/webassets/static` 并通过 `go:embed` 嵌入单 binary。开发时 Vite proxy `/api` 到 Go；也可用 `feishu-mcp web --web-dir web/dist` 覆盖静态目录。核心 inbox 层暂不引入 GORM，使用 `database/sql` + `modernc.org/sqlite`；若以后管理页面 CRUD 复杂度上升，可在 `internal/state` 内部替换为 GORM，不影响 MCP/HTTP 层。

## 推荐工作流

1. `sync_mentions(chat_id=...)`
2. `list_mentions(chat_id=..., unread_only=true, limit=5)`
3. `get_thread(message_id)`
4. 分析代码 → 修复 → 测试 → 提交/部署
5. `reply_to_message(message_id, "原因：...\n修复：...\n提交/部署：...", mark_mention_read=true)`
6. 或使用 `mark_mention(message_id, status="ignored"|"read"|"replied", note=...)`

## 后续可选项

- 为知识助手应用补齐话题读取权限后，`get_thread` 自动返回完整回复列表
- 接入 AWC 的需求 ↔ 飞书 thread_id 关联
- 增加事件驱动的后台 inbox（复用时序/长连接事件）与本地轮询二选一
- 在 `web/` 实现 Svelte 收件箱、搜索、话题详情和已读/回复操作
