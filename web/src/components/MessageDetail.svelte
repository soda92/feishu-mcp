<script lang="ts">
  import { createEventDispatcher } from 'svelte'
  import { get } from 'svelte/store'
  import { t } from '../lib/i18n'
  import { fetchThread, markMention, sendReply, ApiError } from '../lib/api'
  import type { Mention, ThreadResult } from '../lib/types'

  export let item: Mention | null = null
  export let searchMode = false

  const dispatch = createEventDispatcher<{ changed: Mention }>()
  const tr = (key: string, params?: Record<string, string | number>) => get(t)(key, params)

  let note = ''
  let replyText = ''
  let markReplied = true
  let replyBusy = false
  let marking = false
  let markingStatus = ''
  let replyError = ''
  let replySuccess = ''
  let markError = ''
  let threadLoading = false
  let threadError = ''
  let thread: ThreadResult | null = null
  let lastId: string | null = null

  $: tracked = Boolean(item && item.status)
  $: if (item && item.message_id !== lastId) {
    lastId = item.message_id
    note = item.note || ''
    replyText = ''
    replyError = ''
    replySuccess = ''
    markError = ''
    thread = null
    threadError = ''
    markReplied = true
  }

  function extractReplyId(out: any): string {
    return out?.data?.message_id || out?.message_id || out?.data?.message?.message_id || ''
  }

  async function mark(status: string) {
    if (!item) return
    marking = true
    markingStatus = status
    markError = ''
    try {
      const updated = await markMention(item.message_id, { status, note: note.trim() })
      dispatch('changed', updated)
    } catch (e) {
      markError = e instanceof ApiError ? e.message : String(e)
    } finally {
      marking = false
      markingStatus = ''
    }
  }

  async function send() {
    if (!item) return
    const text = replyText.trim()
    if (!text) {
      replyError = tr('detail.replyPlaceholder')
      return
    }
    replyBusy = true
    replyError = ''
    replySuccess = ''
    try {
      const out = await sendReply({
        message_id: item.message_id,
        text,
        markdown: true,
        reply_in_thread: true,
        mark_mention_read: tracked && markReplied,
        mention_note: note.trim(),
      })
      replySuccess = tr('detail.replied')
      replyText = ''
      if (tracked && markReplied) {
        dispatch('changed', {
          ...item,
          status: 'replied',
          reply_message_id: extractReplyId(out) || item.reply_message_id,
          replied_at: new Date().toISOString(),
          note: note.trim() || item.note,
        })
      }
    } catch (e) {
      replyError = e instanceof ApiError ? e.message : String(e)
    } finally {
      replyBusy = false
    }
  }

  function onReplyKeydown(event: KeyboardEvent) {
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter') {
      event.preventDefault()
      send()
    }
  }

  async function loadThread() {
    if (!item) return
    threadLoading = true
    threadError = ''
    try {
      thread = await fetchThread(item.message_id, 50)
    } catch (e) {
      threadError = e instanceof ApiError ? e.message : String(e)
    } finally {
      threadLoading = false
    }
  }
</script>

<div class="panel-header">
  <div class="panel-title">{$t('detail.title')}</div>
  {#if item && tracked}
    <span class="badge {item.status}">{$t(`status.${item.status}Badge`)}</span>
  {/if}
</div>

{#if !item}
  <div class="detail">
    <div class="empty">
      <div class="icon">💬</div>
      <div class="title">{$t(searchMode ? 'detail.emptySearch' : 'detail.empty')}</div>
    </div>
  </div>
{:else}
  <div class="detail">
    {#if searchMode && !tracked}
      <div class="alert">{$t('detail.searchHint')}</div>
    {/if}

    <div class="detail-meta">
      <div class="meta-item">
        <div class="k">{$t('detail.sender')}</div>
        <div class="v">{item.sender_name || item.sender_open_id || '—'}</div>
      </div>
      <div class="meta-item">
        <div class="k">{$t('detail.time')}</div>
        <div class="v">{item.create_time || $t('time.unknown')}</div>
      </div>
      <div class="meta-item">
        <div class="k">{$t('detail.chat')}</div>
        <div class="v mono-wrap">{item.chat_id || '—'}</div>
      </div>
      <div class="meta-item">
        <div class="k">{$t('detail.messageId')}</div>
        <div class="v mono-wrap">{item.message_id}</div>
      </div>
      {#if item.thread_id}
        <div class="meta-item" style="grid-column:1/-1">
          <div class="k">{$t('detail.thread')}</div>
          <div class="v mono-wrap">{item.thread_id}</div>
        </div>
      {/if}
    </div>

    <div class="section" style="margin-top:0">
      <div class="section-title">{$t('detail.original')}</div>
      <div class="message-text">{item.text || item.text_preview || $t('detail.noContent')}</div>
    </div>

    {#if tracked}
      <div class="section">
        <div class="section-title">{$t('detail.status')}</div>
        <label class="checkbox" style="margin-bottom:8px;display:flex">
          <span>{$t('detail.note')}</span>
          <input class="input" style="flex:1;margin-left:8px" bind:value={note} placeholder={$t('detail.comment')} />
        </label>
        {#if markError}<div class="alert error" style="margin-bottom:8px">{markError}</div>{/if}
        <div class="action-row">
          {#if item.status !== 'read' && item.status !== 'replied'}
            <button class="btn small" disabled={marking} on:click={() => mark('read')}>
              {#if marking && markingStatus === 'read'}<span class="spinner"></span>{/if}{$t('detail.markRead')}
            </button>
          {/if}
          {#if item.status !== 'ignored'}
            <button class="btn small danger" disabled={marking} on:click={() => mark('ignored')}>
              {#if marking && markingStatus === 'ignored'}<span class="spinner"></span>{/if}{$t('detail.markIgnored')}
            </button>
          {/if}
          {#if item.status === 'read' || item.status === 'ignored'}
            <button class="btn small ghost" disabled={marking} on:click={() => mark('unread')}>
              {$t('detail.markUnread')}
            </button>
          {/if}
        </div>
      </div>
    {/if}

    <div class="section">
      <div class="section-title">{$t('detail.reply')}</div>
      <div class="reply-box">
        {#if replyError}<div class="alert error" style="margin:0">{replyError}</div>{/if}
        {#if replySuccess}<div class="alert" style="margin:0">{replySuccess}</div>{/if}
        <textarea
          rows="5"
          bind:value={replyText}
          placeholder={$t('detail.replyPlaceholder')}
          on:keydown={onReplyKeydown}
          disabled={replyBusy}
        ></textarea>
        <div class="reply-options">
          {#if tracked}
            <label class="checkbox">
              <input type="checkbox" bind:checked={markReplied} />
              {$t('detail.markReplied')}
            </label>
          {/if}
          <button class="btn primary" on:click={send} disabled={replyBusy || !replyText.trim()}>
            {#if replyBusy}<span class="spinner" />{/if}
            {replyBusy ? $t('detail.sending') : $t('detail.sendReply')}
          </button>
        </div>
      </div>
    </div>

    <div class="section">
      <div class="section-title">
        <span>{$t('detail.thread')}</span>
        <button class="btn small" on:click={loadThread} disabled={threadLoading}>
          {#if threadLoading}<span class="spinner" />{/if}
          {threadLoading ? $t('detail.loadingThread') : $t('detail.loadThread')}
        </button>
      </div>
      {#if threadError}
        <div class="alert error">{threadError}</div>
      {/if}
      {#if thread}
        {#if thread.warning}
          <div class="alert warn"><strong>{$t('detail.threadWarning')}：</strong>{thread.warning}</div>
        {/if}
        {#if thread.messages?.length}
          <div class="section-title">
            <span>{$t('detail.threadLoaded', { n: thread.messages.length })}</span>
          </div>
          <div class="thread-list">
            {#each thread.messages as msg (msg.message_id)}
              <div class="thread-message">
                <div class="head">
                  <span>{msg.sender_name || msg.sender_open_id || '—'}</span>
                  <span>{msg.create_time || ''}</span>
                </div>
                <div class="body">{msg.text || $t('detail.noContent')}</div>
              </div>
            {/each}
          </div>
        {/if}
      {/if}
    </div>
  </div>
{/if}
