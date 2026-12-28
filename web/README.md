# web (future dashboard)

Reserved for the local Svelte 5 + Vite + TypeScript dashboard.

Suggested setup:

```bash
npm create vite@latest . -- --template svelte-ts
# dev proxy /api -> http://127.0.0.1:17890
npm run build   # outputs dist/, served by: feishu-mcp web --web-dir web/dist
```

Planned pages: mention inbox, search, thread context, mark read/replied/ignored, direct reply.
