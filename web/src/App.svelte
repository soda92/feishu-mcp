<script lang="ts">
  import { onMount } from 'svelte'
  import InboxView from './components/InboxView.svelte'
  import SearchView from './components/SearchView.svelte'
  import MessageDetail from './components/MessageDetail.svelte'
  import { fetchStatus, syncMentions, ApiError } from './lib/api'
  import type { Mention, StatusResult } from './lib/types'
  import { t, locale, setLocale, type Locale } from './lib/i18n'
  import { theme, setTheme, type ThemeMode } from './lib/theme'

  let status: StatusResult | null = null
  let statusError = ''
  let view: 'inbox' | 'search' = 'inbox'
  let selected: Mention | null = null
  let selectedSource: 'inbox' | 'search' = 'inbox'
  let refreshKey = 0
  let syncing = false
  let syncingError = ''
  let notice = ''

  $: chats = status?.config?.allowed_chat_ids || []
  $: botAvailable = Boolean(status?.lark_cli?.available)
  $: unreadCount = status?.unread_count ?? 0

  async function loadStatus() {
    try {
      status = await fetchStatus()
      statusError = ''
    } catch (e) {
      statusError = e instanceof ApiError ? e.message : String(e)
    }
  }

  async function sync() {
    if (syncing) return
    syncing = true
    syncingError = ''
    notice = ''
    try {
      const res = await syncMentions({ limit: 50 })
      notice = `同步完成：拉取 ${res.fetched} 条，新增 ${res.new} 条，未读 ${res.unread_count} 条`
      if (res.warning) syncingError = res.warning
      refreshKey += 1
      await loadStatus()
    } catch (e) {
      syncingError = e instanceof ApiError ? e.message : String(e)
    } finally {
      syncing = false
    }
  }

  function selectInbox(item: Mention) {
    selected = item
    selectedSource = 'inbox'
  }

  function selectSearch(item: Mention) {
    selected = item
    selectedSource = 'search'
  }

  async function onChanged(updated: Mention) {
    if (selected && updated && updated.message_id === selected.message_id) {
      selected = updated
    }
    refreshKey += 1
    await loadStatus()
  }

  function switchView(next: 'inbox' | 'search') {
    if (view === next) return
    view = next
    selected = null
  }

  function onThemeChange(event: Event) {
    setTheme((event.currentTarget as HTMLSelectElement).value as ThemeMode)
  }

  function onLocaleChange(event: Event) {
    setLocale((event.currentTarget as HTMLSelectElement).value as Locale)
  }

  onMount(() => {
    loadStatus()
  })
</script>

<div class="app-shell">
  <header class="topbar">
    <div class="brand">
      <div class="brand-mark" aria-hidden="true">飞</div>
      <div>
        <h1>{$t('app.title')}</h1>
        <p>{$t('app.subtitle')}</p>
      </div>
    </div>
    <div class="topbar-actions">
      <nav class="tabs" aria-label="views">
        <button class="tab" class:active={view === 'inbox'} on:click={() => switchView('inbox')}>
          {$t('nav.inbox')}{#if unreadCount > 0} <span class="badge count">{unreadCount}</span>{/if}
        </button>
        <button class="tab" class:active={view === 'search'} on:click={() => switchView('search')}>
          {$t('nav.search')}
        </button>
      </nav>
      <button class="btn primary" on:click={sync} disabled={syncing}>
        {#if syncing}<span class="spinner" />{/if}
        {syncing ? $t('action.syncing') : $t('action.sync')}
      </button>
      <select class="select" value={$theme} on:change={onThemeChange} aria-label={$t('aria.theme')} title={$t('theme.label')}>
        <option value="auto">◐ {$t('theme.auto')}</option>
        <option value="light">☀ {$t('theme.light')}</option>
        <option value="dark">☾ {$t('theme.dark')}</option>
      </select>
      <select class="select" value={$locale} on:change={onLocaleChange} aria-label={$t('aria.language')} title={$t('lang.label')}>
        <option value="zh-CN">中文</option>
        <option value="en-US">English</option>
      </select>
    </div>
  </header>

  {#if statusError}
    <div class="alert error" role="alert">
      {$t('error.network')}：{statusError}
      <button class="btn small" style="margin-left:8px" on:click={loadStatus}>{$t('offline.retry')}</button>
    </div>
  {/if}
  {#if syncingError}
    <div class="alert error" role="alert">{syncingError}</div>
  {/if}
  {#if notice}
    <div class="alert" role="status">{notice}</div>
  {/if}

  <section class="status-strip" aria-label="status">
    <div class="stat-card">
      <div class="label">{$t('status.identity')}</div>
      <div class="value">
        <span class="device-dot" class:offline={!botAvailable}></span>
        {status?.lark_cli?.identity || 'bot'}
      </div>
      <div class="sub">
        {botAvailable ? $t('status.online') : $t('status.offline')} · {status?.config?.allowed_chat_ids?.length || 0} {$t('status.chats')}
      </div>
    </div>
    <div class="stat-card">
      <div class="label">{$t('status.unread')}</div>
      <div class="value">{unreadCount}</div>
      <div class="sub">{$t('inbox.unreadCount', { n: unreadCount })}</div>
    </div>
    <div class="stat-card">
      <div class="label">{$t('status.lastSync')}</div>
      <div class="value" style="font-size:13px">{status?.last_sync_at || $t('status.never')}</div>
      <div class="sub mono">{status?.config?.default_chat_id || ''}</div>
    </div>
  </section>

  <main class="workspace">
    <section class="panel" aria-label={view === 'inbox' ? $t('nav.inbox') : $t('nav.search')}>
      {#if view === 'inbox'}
        <InboxView {chats} selectedId={selected?.message_id || ''} {refreshKey} on:select={(e) => selectInbox(e.detail)} />
      {:else}
        <SearchView {chats} selectedId={selected?.message_id || ''} on:select={(e) => selectSearch(e.detail)} />
      {/if}
    </section>
    <section class="panel" aria-label={$t('detail.title')}>
      <MessageDetail item={selected} searchMode={selectedSource === 'search'} on:changed={(e) => onChanged(e.detail)} />
    </section>
  </main>
</div>
