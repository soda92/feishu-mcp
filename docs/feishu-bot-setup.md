# 飞书「AWC 知识助手」机器人创建指南

本指南用于创建 `feishu-mcp` 使用的独立飞书自建应用：

- 发送 AWC 需求摘要 / 链接到飞书话题群
- 创建、写入飞书云文档（例如 postmortem）
- 不负责监听话题消息或创建 AWC 需求；那部分由现有的「AWC 需求助手」负责

`feishu-mcp` 的底层使用官方开源的 [`lark-cli`](https://github.com/larksuite/cli)，
固定以 `--as bot` 机器人身份调用；应用凭证由 lark-cli 保存在
`~/.lark-cli/config.json`（权限 600）或系统 keychain，不写入本仓库。

> 如果你只是临时测试，也可以复用现有「AWC 需求助手」的 app_id/app_secret；
> 但长期建议使用本指南创建独立应用，权限更小、身份更清晰。

## 1. 应用基础信息

打开 [飞书开放平台](https://open.feishu.cn/app)，创建**企业自建应用**：

- 应用名称：`AWC 知识助手`
- 应用描述：
  > 用于发送 AWC 消息/话题摘要，创建和更新飞书云文档（如 postmortem），不参与群消息监听。
- 应用图标：使用内置图标即可，例如蓝色/青绿色背景 + 文档/书签/标签图标

也可以走 lark-cli 的浏览器创建流程：

```bash
lark-cli config init --new
```

## 2. 开启机器人能力

进入应用：

- 「添加应用能力」→ 开启 **机器人**

## 3. 权限配置（最小权限）

| 权限 | 说明 | 用途 |
| --- | --- | --- |
| `im:message:send_as_bot` | 以应用身份发消息 | 发送群消息 / 回复话题消息 |
| `docx:document` | 创建和编辑新版云文档 | 创建 postmortem 等文档、写入内容 |

如果开放平台把创建和编辑拆成两个权限，也可以分别选：

- `docx:document:create`
- `docx:document:write_only`

### 文件夹与共享权限

如果要指定文件夹创建文档，或把文档分享给你/群：

- 通常需要 `drive:drive`（或开放平台显示的云文档文件/权限管理权限）
- 还需要在飞书云空间里把「AWC 知识助手」添加为目标文件夹的协作者

> 注意：使用 `tenant_access_token` 创建文档时，指定 `folder_token` 需要应用有该文件夹权限。
> 如果不确定，可以先让应用在根目录创建文档，再把文档共享给个人/群；或者先建共享文件夹并添加应用为协作者。
>
> lark-cli 在 `--as bot` 创建文档成功后，会尝试给当前 CLI 用户的 `open_id` 授予
> `full_access`；如返回 `permission_grant.status=failed/skipped`，按响应里的
> `message` / `hint` 处理，必要时手动把文档共享给自己或目标群。

### 不需要申请的权限

- 不需要 `im:message.send_as_user` / `user_access_token`（不适合当前本地 MCP）
- 不需要通讯录、手机号、邮箱、群管理权限
- 只发消息/建文档时，不需要订阅 `im.message.receive_v1`
- 如果需要查群列表/群信息，再按需加 `im:chat:readonly`

> 实际调用若缺少权限，lark-cli 会在错误 JSON 中返回 `missing_scopes` 和
> `console_url`，可直接按提示去开发者后台开通并重新发布版本。

## 4. 可用范围与发布

1. 「应用可用范围」设置给需要的成员/部门
2. 创建版本并发布
3. 把「AWC 知识助手」机器人拉进目标群（例如需求话题群）

当前需求话题群 `chat_id`：

```text
oc_1e915868869094d644b9573af350b7df
```

其他群的 `chat_id` 获取方式：

- 如果应用申请了 `im:chat:readonly`，可以调用获取群列表接口查询
- 或在飞书群里使用需求助手调试事件拿到 `chat_id`
- 或在群链接/群 ID 相关接口中获取

## 5. 云文档共享文件夹

1. 在飞书云空间新建一个共享文件夹，例如 `AWC 知识库`
2. 右键文件夹 → 共享/添加协作者 → 添加 `AWC 知识助手` 为可编辑协作者
3. 打开文件夹，从链接获取 `folder_token`：

```text
https://<tenant>.feishu.cn/drive/folder/<folder_token>
```

例如：

```text
https://xxx.feishu.cn/drive/folder/fldcnxxxxxxxx
```

然后将 `folder_token` 放入 `~/.config/feishu-mcp/config.json` 的
`default_folder_token` / `allowed_folder_tokens`。

## 6. 安装并配置 lark-cli

```bash
npx @larksuite/cli@latest install
lark-cli --version
```

把应用凭证写入 lark-cli，secret 从 stdin 传入，避免进入 shell history / 进程列表：

```bash
read -rsp "App Secret: " LARK_APP_SECRET; echo
printf '%s\n' "$LARK_APP_SECRET" | lark-cli config init \
  --app-id cli_xxxxxxxx \
  --app-secret-stdin \
  --brand feishu
unset LARK_APP_SECRET
```

Bot 身份只需要 appId + appSecret，**不需要** `lark-cli auth login`：

```bash
lark-cli config show      # secret 已脱敏
lark-cli whoami           # 应显示 identity=bot, tokenStatus=ready
```

## 7. 配置 feishu-mcp

```bash
mkdir -p ~/.config/feishu-mcp
chmod 700 ~/.config/feishu-mcp
cp config.example.json ~/.config/feishu-mcp/config.json
chmod 600 ~/.config/feishu-mcp/config.json
```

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

`feishu-mcp` 只允许向白名单内的 `chat_id` / `folder_token` 写入，且强制 `--as bot`。

## 8. 验证清单

创建并发布应用后，逐项验证：

1. `lark-cli whoami` 返回 `identity=bot`、`available=true`、`tokenStatus=ready`
2. `feishu-mcp check` 正常输出配置摘要和 bot 身份
3. 先 dry-run 验证请求结构：
   ```bash
   lark-cli im +messages-send --as bot \
     --chat-id oc_xxx --markdown "AWC 测试" --dry-run
   printf '# Postmortem\n\n- item\n' | lark-cli docs +create --as bot \
     --title "Postmortem dry-run" --doc-format markdown --content - --dry-run
   ```
4. 真实发送一条测试消息（确认机器人已在目标群）
5. 回复一条已有消息，确认仍在话题线程里
6. 在共享文件夹下创建一篇测试 docx，确认返回文档 URL
7. 用个人账号打开文档，确认有查看/编辑权限

> dry-run 只校验请求结构，不校验机器人是否已在目标群；
> 若真实发送失败并提示 `Bot/User can NOT be out of the chat`，请把机器人拉进该群。

## 9. 常见问题

| 现象 | 排查方向 |
| --- | --- |
| 发消息返回权限错误 | 是否已开启 `im:message:send_as_bot`，版本是否已发布 |
| 机器人不在群里 | 手动把机器人拉进目标群 |
| 创建文档成功但个人看不到 | 文件夹协作者/文档共享权限是否配置；检查 `permission_grant` |
| 指定 `folder_token` 返回无权限 | 应用是否已添加为该文件夹协作者 |
| lark-cli 报 `not_configured` | 先执行 `lark-cli config init` 配置 appId/appSecret |
| 需要用户身份发言 | 当前不使用 send-as-user；`feishu-mcp` 固定 `--as bot` |
| 不同应用 `open_id` 不一致 | `open_id` 是应用维度；跨 bot 关联使用 `union_id` 或独立绑定 |

## 10. 与现有「AWC 需求助手」的关系

- 「AWC 需求助手」：监听话题群 @，整理话题并创建 AWC 需求
- 「AWC 知识助手」：由本地 `feishu-mcp` / `lark-cli` 调用，负责发消息/建文档/同步需求链接

两者不需要互相调用；本地 OpenCode 依次调用 `awc-mcp` 和 `feishu-mcp` 即可。

## 参考

- lark-cli 仓库：https://github.com/larksuite/cli
- 官方嵌入说明：https://open.larksuite.com/document/mcp_open_tools/feishu-cli/embed-feishu-cli-in-agent
