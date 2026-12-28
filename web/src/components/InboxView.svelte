<script lang="ts">
  import { createEventDispatcher, onMount } from 'svelte'
  import { fetchMentions, ApiError } from '../lib/api'
  import { t } from '../lib/i18n'
  import type { Mention } from '../lib/types'

  export let selectedId = ''
  export let refreshKey = 0
  export let chats: string[] = []

  const dispatch = createEventDispatcher<{ select: Mention; count: { total: number; unread: number } }>()

  let statusFilter = 'unread'
  let chatFilter = ''
  let limit = 50
  let items: Mention[] = []
  let total = 0
  let unread = 0
  let loading = false
  let error = ''
  let mounted = false
  let lastRefresh = -1

  const filterTabs = [
    { value: 'unread', key: 'filter.unread' },
    { value: 'read', key: 'filter.read' },
    { value: 'replied', key: 'filter.replied' },
    { value: 'ignored', key: 'filter.ignored' },
    { value: 'all', key: 'filter.all' },
  ]

  async function load() {
    loading = true
    error = ''
    try {
      const res = await fetchMentions({
        chat_id: chatFilter || undefined,
        unread_only: statusFilter === 'unread',
        status: statusFilter !== 'unread' && statusFilter !== 'all' ? statusFilter : undefined,
        limit,
        order: 'desc',
      })
      items = res.items || []
      total = res.count || 0
      unread = res.unread_count || 0
      dispatch('count', { total, unread })
    } catch (e) {
      error = e instanceof ApiError ? e.message : String(e)
    } finally {
      loading = false
    }
  }

  function selectTab(value: string) {
    if (statusFilter === value) return
    statusFilter = value
    load()
  }

  function selectItem(item: Mention) {
    dispatch('select', item)
  }

  onMount(() => {
    mounted = true
    lastRefresh = refreshKey
    load()
  })

  $: if (mounted && refreshKey !== lastRefresh) {
    lastRefresh = refreshKey
    load()
  }
</script>

{#if error}
  <div class="alert error" role="alert">{error}</div>
{/if}

<div class="panel-header">
  <div class="panel-title">
    <span>{$t('nav.inbox')}</span>
    {#if unread > 0}
      <span class="badge count">{unread}</span>
    {/if}
  </div>
  <div class="tabs" role="tablist">
    {#each filterTabs as tab (tab.value)}
      <button
        class="tab"
        class:active={statusFilter === tab.value}
        role="tab"
        aria-selected={statusFilter === tab.value}
        on:click={() => selectTab(tab.value)}
      >{$t(tab.key)}</button>
    {/each}
  </div>
</div>

<div class="filters">
  <select class="select" bind:value={chatFilter} on:change={load} aria-label={$t('filter.chat')}>
    <option value="">{$t('filter.allChats')}</option>
    {#each chats as chat (chat)}
      <option value={chat}>{chat}</option>
    {/each}
  </select>
  <select class="select" bind:value={limit} on:change={load} aria-label={$t('filter.limit')}>
    <option value={20}>20</option>
    <option value={50}>50</option>
    <option value={100}>100</option>
  </select>
  <span class="hint" style="margin-left:auto;align-self:center">{$t('inbox.total', { n: total })}</span>
</div>

<div class="list" aria-label={$t('aria.sidebar')}>
  {#if loading && !items.length}
    <div class="empty">
      <div class="spinner" />
      <div style="margin-top:8px">{$t('action.loading')}</div>
    </div>
  {:else if !items.length}
    <div class="empty">
      <div class="icon">✉</div>
      <div class="title">{$t('inbox.empty')}</div>
      <div>{$t('inbox.emptyHint')}</div>
    </div>
  {:else}
    {#each items as item (item.message_id)}
      <button
        class="message-row"
        class:selected={selectedId === item.message_id}
        on:click={() => selectItem(item)}
      >
        <div class="row-top">
          <span class="row-sender">{item.sender_name || item.sender_open_id || '—'}</span>
          <span class="row-time">{item.create_time || $t('time.unknown')}</span>
        </div>
        <div class="row-preview">{item.text_preview || item.text || '—'}</div>
        <div class="row-meta">
          <span class="badge {item.status || 'ignored'}">
            {$t(`status.${item.status || 'unknown'}Badge`)}
          </span>
          <span class="badge chat" title={item.chat_id}>{item.chat_id}</span>
          {#if item.thread_id}<span class="badge">↳ {$t('detail.thread')}</span>{/if}
        </div>
      </button>
    {/each}
  {/if}
</div>
