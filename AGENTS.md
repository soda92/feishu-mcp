# AGENTS.md

## 约定

- 不提交 `config.json`、app_secret、token、测试文档链接或其他私有配置。
- 底层使用官方 `lark-cli`，固定 `--as bot` 机器人身份；不使用需要 OAuth 刷新的 send-as-user。
- 应用凭证只由 lark-cli 管理（`~/.lark-cli/config.json` / keychain），本仓库不重复保存。
- 文档工具限制在配置的文件夹白名单内创建，消息发送限制在配置的群白名单。
- 不暴露任意 `lark-cli api` 调用；只封装固定子命令并解析 `ok == true`。
- 提交信息默认中文，格式 `类型(范围): 中文说明`。

## 工具使用约束（避免过度搜索）

- 处理飞书 @ 提醒时优先走本地收件箱：`sync_mentions`（一次）→ `list_mentions` → `get_thread` → 回复/标记。
- `search_messages` 仅在本地收件箱信息不足时使用，必须限定范围（`chat_id`/`start`/`end`/`limit`），一次任务只做一次有界搜索。
- 不要反复搜索、不要为同一问题串联多个关键词变体、不要在循环里重跑相同查询；先看已有线程/消息数据。
- `get_thread` 在权限不足时会自动回退到 `messages-mget` 并返回 warning，不要重复重试。
- 处理完成后再回复话题并标记 `replied`（或用 `reply_to_message` 的 `mark_mention_read=true`）。
