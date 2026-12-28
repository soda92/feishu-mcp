import { get } from 'svelte/store'
import { t } from './i18n'

export function statusLabel(status?: string) {
  const tr = get(t)
  switch (status) {
    case 'unread':
      return tr('status.unreadBadge')
    case 'read':
      return tr('status.readBadge')
    case 'replied':
      return tr('status.repliedBadge')
    case 'ignored':
      return tr('status.ignoredBadge')
    default:
      return tr('status.unknownBadge')
  }
}

export function formatBytes(n?: number) {
  if (!n) return '0 B'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

export function shortId(value?: string) {
  const s = String(value || '')
  if (s.length <= 16) return s || '—'
  return `${s.slice(0, 8)}…${s.slice(-4)}`
}
