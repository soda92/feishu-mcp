# AGENTS.md

## 约定

- 不提交 `config.json`、app_secret、token、测试文档链接或其他私有配置。
- 底层使用官方 `lark-cli`，固定 `--as bot` 机器人身份；不使用需要 OAuth 刷新的 send-as-user。
- 应用凭证只由 lark-cli 管理（`~/.lark-cli/config.json` / keychain），本仓库不重复保存。
- 文档工具限制在配置的文件夹白名单内创建，消息发送限制在配置的群白名单。
- 不暴露任意 `lark-cli api` 调用；只封装固定子命令并解析 `ok == true`。
- 提交信息默认中文，格式 `类型(范围): 中文说明`。
