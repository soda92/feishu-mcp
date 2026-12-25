# AGENTS.md

## 约定

- 不提交 `config.json`、app_secret、token、测试文档链接或其他私有配置。
- 对象身份使用机器人身份（`tenant_access_token` + `im:message:send_as_bot`），
  不使用需要 OAuth 刷新的 send-as-user。
- 文档工具限制在配置的 `default_folder_token` 内创建，消息发送限制在配置的群白名单。
- 提交信息默认中文，格式 `类型(范围): 中文说明`。
