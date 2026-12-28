<script lang="ts">
  import { createEventDispatcher } from 'svelte'
  import { fetchSearch, ApiError } from '../lib/api'
  import { t } from '../lib/i18n'
  import type { Mention } from '../lib/types'

  export let selectedId = ''
  export let chats: string[] = []

  const dispatch = createEventDispatcher<{ select: Mention }>()

  let query = ''
  let chatId = ''
  let sender = ''
  let start = ''
  let end = ''
  let limit = 20
  let showAdvanced = false
  let loading = false
  let error = ''
  let searched = false
  let results: Mention[] = []
  let hasMore = false

  async function submit() {
    loading = true
    error = ''
    searched = true
    try {
      const res = await fetchSearch({
        query: query.trim(),
        chat_id: chatId,
        sender: sender.trim(),
        start: start.trim(),
        end: end.trim(),
        limit,
      })
      results = res.messages || []
      hasMore = res.has_more
    } catch (e) {
      error = e instanceof ApiError ? e.message : String(e)
      results = []
    } finally {
      loading = false
    }
  }
</script>

<div class="panel-header">
  <div class="panel-title">{$t('nav.search')}</div>
  <button class="btn small ghost" on:click={() => (showAdvanced = !showAdvanced)}>
    {showAdvanced ? '−' : '+'} {$t('search.advanced')}
  </button>
</div>

<form class="search-form" on:submit|preventDefault={submit}>
  <div class="search-row">
    <input class="input" bind:value={query} placeholder={$t('search.placeholder')} />
    <button class="btn primary" type="submit" disabled={loading}>
      {#if loading}<span class="spinner" />{/if}
      {loading ? $t('search.searching') : $t('search.submit')}
    </button>
  </div>
  {#if showAdvanced}
    <div class="search-advanced">
      <label>
        {$t('search.chat')}
        <select class="select" bind:value={chatId}>
          <option value="">{$t('filter.allChats')}</option>
          {#each chats as chat (chat)}
            <option value={chat}>{chat}</option>
          {/each}
        </select>
      </label>
      <label>
        {$t('search.sender')}
        <input class="input" bind:value={sender} placeholder="ou_xxx" />
      </label>
      <label>
        {$t('search.start')}
        <input class="input" bind:value={start} placeholder={$t('search.startPlaceholder')} />
      </label>
      <label>
        {$t('search.end')}
        <input class="input" bind:value={end} placeholder={$t('search.endPlaceholder')} />
      </label>
      <label>
        {$t('filter.limit')}
        <select class="select" bind:value={limit}>
          <option value={20}>20</option>
          <option value={50}>50</option>
          <option value={100}>100</option>
        </select>
      </label>
    </div>
  {/if}
</form>

{#if error}
  <div style="padding:12px 14px 0"><div class="alert error">{error}</div></div>
{/if}

<div class="list" aria-label={$t('nav.search')}>
  {#if loading && !results.length}
    <div class="empty"><div class="spinner" /></div>
  {:else if !searched}
    <div class="empty">
      <div class="icon">⌕</div>
      <div>{$t('search.empty')}</div>
    </div>
  {:else if !results.length}
    <div class="empty">
      <div class="icon">⌕</div>
      <div class="title">{$t('search.noResult')}</div>
    </div>
  {:else}
    <div style="padding:10px 14px 0" class="hint">{$t('search.resultCount', { n: results.length })}{hasMore ? ' · …' : ''}</div>
    {#each results as item (item.message_id)}
      <button
        class="message-row"
        class:selected={selectedId === item.message_id}
        on:click={() => dispatch('select', item)}
      >
        <div class="row-top">
          <span class="row-sender">{item.sender_name || item.sender_open_id || '—'}</span>
          <span class="row-time">{item.create_time || $t('time.unknown')}</span>
        </div>
        <div class="row-preview">{item.text || '—'}</div>
        <div class="row-meta">
          <span class="badge chat" title={item.chat_id}>{item.chat_id}</span>
          {#if item.thread_id}<span class="badge">↳ {$t('detail.thread')}</span>{/if}
          <span class="badge">{$t('status.unknownBadge')}</span>
        </div>
      </button>
    {/each}
  {/if}
</div>
