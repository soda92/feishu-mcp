# web — 飞书 MCP 收件箱

Svelte 5 + Vite + TypeScript 本地管理页，构建产物输出到 `../internal/webassets/static` 并嵌入 Go binary。

```bash
cd web
npm install
npm run dev     # http://localhost:5173，/api 代理到 127.0.0.1:17890
npm run build   # 输出到 internal/webassets/static
```

使用：

```bash
feishu-mcp web  # 打开 http://127.0.0.1:17890
```

功能：收件箱筛选/搜索/话题上下文/回复与状态标记、自动跟随系统浅色/深色主题（可手动切换）、中文默认 i18n（可切英文）。
