export type MentionStatus = 'unread' | 'read' | 'replied' | 'ignored'

export interface Mention {
  message_id: string
  chat_id: string
  thread_id?: string
  root_id?: string
  sender_open_id?: string
  sender_name?: string
  create_time?: string
  create_time_ms?: number
  text_preview?: string
  text?: string
  fetched_at?: string
  read_at?: string
  replied_at?: string
  status?: MentionStatus | ''
  reply_message_id?: string
  note?: string
  updated_at?: string
  // search/thread results may populate these
  sender_type?: string
  msg_type?: string
  mentions?: Array<{ id?: string; key?: string; name?: string }>
  deleted?: boolean
  updated?: boolean
}

export interface ListResult {
  items: Mention[]
  count: number
  unread_count: number
  last_sync_at?: string
}

export interface SyncResult {
  fetched: number
  new: number
  updated: number
  cursor_time?: string
  items: Mention[]
  unread_count: number
  chat_ids: string[]
  warning?: string
}

export interface StatusResult {
  config: {
    lark_cli: string
    default_chat_id: string
    allowed_chat_ids: string[]
    default_folder_token?: string
    allowed_folder_tokens?: string[]
    timeout_seconds?: number
    state_db?: string
    bot_open_id?: string
    default_lookback_hours?: number
  }
  lark_cli: {
    identity?: string
    available?: boolean
    token_status?: string
    message?: string
    profile?: string
  }
  unread_count: number
  last_sync_at?: string
  state_db?: string
}

export interface SearchResult {
  messages: Mention[]
  count: number
  has_more: boolean
  page_token?: string
}

export interface ThreadResult {
  message_id: string
  thread_id?: string
  messages: Mention[]
  mention?: Mention
  warning?: string
}
