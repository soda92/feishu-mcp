import { derived, writable } from 'svelte/store'

export type Locale = 'zh-CN' | 'en-US'

const zhCN: Record<string, string> = {
  'app.title': '飞书 MCP 收件箱',
  'app.subtitle': '@机器人消息、话题上下文与处理记录',
  'nav.inbox': '收件箱',
  'nav.search': '消息搜索',
  'action.sync': '同步最新 @',
  'action.refresh': '刷新',
  'action.syncing': '同步中…',
  'action.loading': '加载中…',
  'action.syncFailed': '同步失败',
  'action.loadFailed': '加载失败',
  'status.bot': '机器人',
  'status.identity': '身份',
  'status.unread': '未读',
  'status.lastSync': '上次同步',
  'status.never': '尚未同步',
  'status.chats': '白名单群',
  'status.available': '可用',
  'status.unavailable': '不可用',
  'status.online': '在线',
  'status.offline': '离线',
  'theme.label': '主题',
  'theme.auto': '自动',
  'theme.light': '浅色',
  'theme.dark': '深色',
  'lang.label': '语言',
  'filter.all': '全部',
  'filter.unread': '未读',
  'filter.read': '已读',
  'filter.replied': '已回复',
  'filter.ignored': '已忽略',
  'filter.chat': '群筛选',
  'filter.allChats': '全部白名单群',
  'filter.limit': '条数',
  'inbox.empty': '当前筛选下没有 mention',
  'inbox.emptyHint': '点击右上角「同步最新 @」拉取最近的 @ 机器人消息',
  'inbox.loadMore': '加载更多',
  'inbox.total': '共 {n} 条',
  'inbox.unreadCount': '{n} 条未读',
  'search.placeholder': '搜索关键词，例如：执行机、报错、医院配置',
  'search.chat': '群',
  'search.sender': '发送人 open_id',
  'search.start': '开始时间',
  'search.end': '结束时间',
  'search.submit': '搜索',
  'search.searching': '搜索中…',
  'search.empty': '输入关键词或筛选条件后搜索白名单群消息',
  'search.noResult': '没有找到匹配消息',
  'search.resultCount': '找到 {n} 条消息',
  'search.advanced': '高级筛选',
  'search.startPlaceholder': '2026-12-28T00:00:00+08:00',
  'search.endPlaceholder': '2026-12-29T00:00:00+08:00',
  'detail.title': '消息详情',
  'detail.empty': '从左侧选择一条消息查看详情',
  'detail.emptySearch': '从搜索结果中选择一条消息查看详情',
  'detail.sender': '发送人',
  'detail.chat': '群',
  'detail.time': '时间',
  'detail.thread': '话题',
  'detail.status': '状态',
  'detail.messageId': '消息 ID',
  'detail.note': '处理备注',
  'detail.comment': '备注（可选）',
  'detail.reply': '回复',
  'detail.replyPlaceholder': '输入回复内容，支持 Markdown…（Ctrl/⌘ + Enter 发送）',
  'detail.sendReply': '发送回复',
  'detail.sending': '发送中…',
  'detail.markReplied': '发送后标记为已回复',
  'detail.loadThread': '加载话题上下文',
  'detail.loadingThread': '加载话题中…',
  'detail.threadLoaded': '话题消息（{n} 条）',
  'detail.threadWarning': '话题读取提示',
  'detail.markRead': '标记已读',
  'detail.markIgnored': '忽略',
  'detail.markUnread': '重新标为未读',
  'detail.saved': '已更新状态',
  'detail.replied': '回复已发送',
  'detail.replyFailed': '回复失败',
  'detail.markFailed': '更新状态失败',
  'detail.threadFailed': '读取话题失败',
  'detail.original': '原始消息',
  'detail.searchHint': '该消息来自搜索结果，未在本地收件箱中；回复后不会自动更新收件箱状态。',
  'detail.openApp': '在飞书中打开',
  'detail.noContent': '（无文本内容）',
  'status.unreadBadge': '未读',
  'status.readBadge': '已读',
  'status.repliedBadge': '已回复',
  'status.ignoredBadge': '忽略',
  'status.unknownBadge': '未收录',
  'time.unknown': '未知时间',
  'error.network': '无法连接本地 feishu-mcp web 服务，请确认已运行 feishu-mcp web',
  'aria.sidebar': '消息列表',
  'aria.theme': '主题模式',
  'aria.language': '界面语言',
  'offline.banner': '本地服务未连接',
  'offline.retry': '重试',
}

const enUS: Record<string, string> = {
  'app.title': 'Feishu MCP Inbox',
  'app.subtitle': '@bot mentions, thread context and handling records',
  'nav.inbox': 'Inbox',
  'nav.search': 'Search',
  'action.sync': 'Sync @ mentions',
  'action.refresh': 'Refresh',
  'action.syncing': 'Syncing…',
  'action.loading': 'Loading…',
  'action.syncFailed': 'Sync failed',
  'action.loadFailed': 'Load failed',
  'status.bot': 'Bot',
  'status.identity': 'Identity',
  'status.unread': 'Unread',
  'status.lastSync': 'Last sync',
  'status.never': 'Never synced',
  'status.chats': 'Allowed chats',
  'status.available': 'available',
  'status.unavailable': 'unavailable',
  'status.online': 'Online',
  'status.offline': 'Offline',
  'theme.label': 'Theme',
  'theme.auto': 'Auto',
  'theme.light': 'Light',
  'theme.dark': 'Dark',
  'lang.label': 'Language',
  'filter.all': 'All',
  'filter.unread': 'Unread',
  'filter.read': 'Read',
  'filter.replied': 'Replied',
  'filter.ignored': 'Ignored',
  'filter.chat': 'Chat',
  'filter.allChats': 'All allowed chats',
  'filter.limit': 'Limit',
  'inbox.empty': 'No mentions match the current filter',
  'inbox.emptyHint': 'Click "Sync @ mentions" to fetch recent @bot messages',
  'inbox.loadMore': 'Load more',
  'inbox.total': '{n} total',
  'inbox.unreadCount': '{n} unread',
  'search.placeholder': 'Search keyword, e.g. worker, error, hospital config',
  'search.chat': 'Chat',
  'search.sender': 'Sender open_id',
  'search.start': 'Start time',
  'search.end': 'End time',
  'search.submit': 'Search',
  'search.searching': 'Searching…',
  'search.empty': 'Enter a keyword or filters to search allowed chats',
  'search.noResult': 'No matching messages',
  'search.resultCount': '{n} messages found',
  'search.advanced': 'Advanced filters',
  'search.startPlaceholder': '2026-12-28T00:00:00+08:00',
  'search.endPlaceholder': '2026-12-29T00:00:00+08:00',
  'detail.title': 'Message detail',
  'detail.empty': 'Select a message on the left to view details',
  'detail.emptySearch': 'Select a search result to view details',
  'detail.sender': 'Sender',
  'detail.chat': 'Chat',
  'detail.time': 'Time',
  'detail.thread': 'Thread',
  'detail.status': 'Status',
  'detail.messageId': 'Message ID',
  'detail.note': 'Note',
  'detail.comment': 'Note (optional)',
  'detail.reply': 'Reply',
  'detail.replyPlaceholder': 'Write a reply, Markdown supported… (Ctrl/⌘ + Enter to send)',
  'detail.sendReply': 'Send reply',
  'detail.sending': 'Sending…',
  'detail.markReplied': 'Mark mention replied after sending',
  'detail.loadThread': 'Load thread context',
  'detail.loadingThread': 'Loading thread…',
  'detail.threadLoaded': 'Thread messages ({n})',
  'detail.threadWarning': 'Thread notice',
  'detail.markRead': 'Mark read',
  'detail.markIgnored': 'Ignore',
  'detail.markUnread': 'Mark unread',
  'detail.saved': 'Status updated',
  'detail.replied': 'Reply sent',
  'detail.replyFailed': 'Reply failed',
  'detail.markFailed': 'Update failed',
  'detail.threadFailed': 'Failed to load thread',
  'detail.original': 'Original message',
  'detail.searchHint': 'This message came from search and is not in the local inbox; reply will not update inbox state.',
  'detail.openApp': 'Open in Feishu',
  'detail.noContent': '(no text content)',
  'status.unreadBadge': 'Unread',
  'status.readBadge': 'Read',
  'status.repliedBadge': 'Replied',
  'status.ignoredBadge': 'Ignored',
  'status.unknownBadge': 'Not tracked',
  'time.unknown': 'Unknown time',
  'error.network': 'Cannot reach local feishu-mcp web service; make sure feishu-mcp web is running',
  'aria.sidebar': 'Message list',
  'aria.theme': 'Theme mode',
  'aria.language': 'Interface language',
  'offline.banner': 'Local service unavailable',
  'offline.retry': 'Retry',
}

const dictionaries: Record<Locale, Record<string, string>> = {
  'zh-CN': zhCN,
  'en-US': enUS,
}

const STORAGE_KEY = 'feishu-mcp-locale'

function readLocale(): Locale {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'zh-CN' || saved === 'en-US') return saved
  } catch {
    // ignore
  }
  // 默认中文，符合当前团队使用习惯
  return 'zh-CN'
}

export const locale = writable<Locale>(readLocale())

export function setLocale(next: Locale) {
  locale.set(next)
  try {
    localStorage.setItem(STORAGE_KEY, next)
  } catch {
    // ignore
  }
  if (typeof document !== 'undefined') {
    document.documentElement.lang = next
  }
}

export function translate(lang: Locale, key: string, params?: Record<string, string | number>) {
  let text = dictionaries[lang]?.[key] ?? dictionaries['zh-CN'][key] ?? key
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      text = text.replaceAll(`{${k}}`, String(v))
    }
  }
  return text
}

export const t = derived(locale, ($locale) => (key: string, params?: Record<string, string | number>) =>
  translate($locale, key, params),
)
