import type { ListResult, Mention, SearchResult, StatusResult, SyncResult, ThreadResult } from './types'

class ApiError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json', ...(init?.headers || {}) },
    ...init,
  })
  const text = await res.text()
  let data: any = null
  try {
    data = text ? JSON.parse(text) : null
  } catch {
    data = null
  }
  if (!res.ok) {
    throw new ApiError(data?.error || res.statusText || '请求失败', res.status)
  }
  return data as T
}

export function fetchStatus() {
  return request<StatusResult>('/api/status')
}

export function fetchMentions(params: {
  chat_id?: string
  unread_only?: boolean
  status?: string
  limit?: number
  order?: string
}) {
  const q = new URLSearchParams()
  if (params.chat_id) q.set('chat_id', params.chat_id)
  q.set('unread_only', String(params.unread_only ?? true))
  if (params.status) q.set('status', params.status)
  if (params.limit) q.set('limit', String(params.limit))
  if (params.order) q.set('order', params.order)
  return request<ListResult>(`/api/mentions?${q.toString()}`)
}

export function syncMentions(body: { chat_id?: string; since?: string; limit?: number; page_limit?: number } = {}) {
  return request<SyncResult>('/api/mentions/sync', { method: 'POST', body: JSON.stringify(body) })
}

export function markMention(messageId: string, body: { status: string; note?: string; reply_message_id?: string }) {
  return request<Mention>(`/api/mentions/${encodeURIComponent(messageId)}/mark`, {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export function fetchSearch(params: {
  query?: string
  chat_id?: string
  sender?: string
  start?: string
  end?: string
  limit?: number
  page_all?: boolean
  page_limit?: number
}) {
  const q = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== null && v !== '') q.set(k, String(v))
  })
  return request<SearchResult>(`/api/search?${q.toString()}`)
}

export function fetchThread(messageId: string, limit = 50) {
  return request<ThreadResult>(`/api/mentions/${encodeURIComponent(messageId)}/thread?limit=${limit}`)
}

export function sendReply(body: {
  message_id: string
  text: string
  markdown?: boolean
  reply_in_thread?: boolean
  idempotency_key?: string
  mark_mention_read?: boolean
  mention_note?: string
}) {
  return request<Record<string, any>>('/api/reply', { method: 'POST', body: JSON.stringify(body) })
}

export { ApiError }
