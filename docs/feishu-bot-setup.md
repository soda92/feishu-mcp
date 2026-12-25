# 飞书「AWC 知识助手」机器人创建指南

本指南用于创建 `feishu-mcp` 使用的独立飞书自建应用：

- 发送 AWC 需求摘要 / 链接到飞书话题群
- 创建、写入飞书云文档（例如 postmortem）
- 不负责监听话题消息或创建 AWC 需求；那部分由现有的「AWC 需求助手」负责

> 如果你只是临时测试，也可以复用现有「AWC 需求助手」的 app_id/app_secret；
> 但长期建议使用本指南创建独立应用，权限更小、身份更清晰。

## 1. 应用基础信息

打开 [飞书开放平台](https://open.feishu.cn/app)，创建**企业自建应用**：

- 应用名称：`AWC 知识助手`
- 应用描述：
  > 用于发送 AWC 消息/话题摘要，创建和更新飞书云文档（如 postmortem），不参与群消息监听。
- 应用图标：使用内置图标即可，例如蓝色/青绿色背景 + 文档/书签/标签图标

## 2. 开启机器人能力

进入应用：

- 「添加应用能力」→ 开启 **机器人**

## 3. 权限配置（最小权限）

### 必需权限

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

### 不需要申请的权限

- 不需要 `im:message.send_as_user` / `user_access_token`（需要 OAuth 授权和 refresh token，不适合当前本地 MCP）
- 不需要通讯录、手机号、邮箱、群管理权限
- 只发消息/建文档时，不需要订阅 `im.message.receive_v1`
- 如果需要查群列表/群信息，再按需加 `im:chat:readonly`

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

然后将 `folder_token` 放入本地配置。

## 6. 本地配置

不要把 `app_secret` 写入仓库、OpenCode 配置或聊天记录。

```bash
mkdir -p ~/.config/feishu-mcp
chmod 700 ~/.config/feishu-mcp
cat > ~/.config/feishu-mcp/config.json <<'JSON'
{
  "app_id": "cli_xxxxxxxx",
  "app_secret": "xxxxxxxx",
  "base_url": "https://open.feishu.cn",
  "default_chat_id": "oc_1e915868869094d644b9573af350b7df",
  "default_folder_token": "fldcnxxxxxxxx",
  "doc_domain": "https://your-tenant.feishu.cn"
}
JSON
chmod 600 ~/.config/feishu-mcp/config.json
```

## 7. 验证清单

创建并发布应用后，逐项验证：

1. 用 `app_id/app_secret` 获取 `tenant_access_token`
2. 调用 `bot/v3/info`，确认返回机器人信息（可拿到 bot 的 `open_id`）
3. 向测试群 `default_chat_id` 发送一条文本消息
4. 回复一条已有消息，确认仍留在话题线程里
5. 在共享文件夹下创建一篇测试 docx，确认返回文档 URL
6. 用个人账号打开文档，确认有查看/编辑权限

## 8. 常见问题

| 现象 | 排查方向 |
| --- | --- |
| 发消息返回权限错误 | 是否已开启 `im:message:send_as_bot`，版本是否已发布 |
| 机器人不在群里 | 手动把机器人拉进目标群 |
| 创建文档成功但个人看不到 | 文件夹协作者/文档共享权限是否配置 |
| 指定 `folder_token` 返回无权限 | 应用是否已添加为该文件夹协作者 |
| 需要用户身份发言 | 当前不使用 send-as-user；若必须，需要另建 OAuth user token 流程 |
| 不同应用 `open_id` 不一致 | `open_id` 是应用维度；跨 bot 关联使用 `union_id` 或独立绑定 |

## 9. 与现有「AWC 需求助手」的关系

- 「AWC 需求助手」：监听话题群 @，整理话题并创建 AWC 需求
- 「AWC 知识助手」：由本地 `feishu-mcp` 调用，负责发消息/建文档/同步需求链接

两者不需要互相调用；本地 OpenCode 依次调用 `awc-mcp` 和 `feishu-mcp` 即可。
