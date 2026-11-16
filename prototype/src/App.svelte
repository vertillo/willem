<script>
  import Icon from './components/Icon.svelte';
  import { createDemoLibrary, queryPage, resolveSelection } from './lib/library.js';
  import { loadDemo, saveDemo, resetDemo } from './lib/persistence.js';

  const tracks = createDemoLibrary();
  let storage;
  try { storage = window.localStorage; } catch { storage = null; }
  const initialTheme = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  const defaultState = () => ({
    authenticated: false, selection: { ids: [] },
    filters: { query: '', location: 'all', format: 'all', status: 'all' },
    page: 1, theme: initialTheme
  });
  const saved = loadDemo(storage);
  let state = $state(saved ? { ...saved, theme: saved.theme ?? initialTheme } : defaultState());
  let username = $state('');
  let password = $state('');
  let loginError = $state('');
  let storageError = $state('');
  let notice = $state('');
  let accountMenu = $state();
  let mainHeading = $state();
  let loginHeading = $state();
  const formats = ['MP3', 'FLAC', 'M4A', 'OGG', 'OPUS', 'WAV', 'AIFF'];
  const locations = [
    { value: 'all', label: 'All files', count: 48 },
    { value: 'incoming', label: 'Inbox', count: 36 },
    { value: 'destination', label: 'Processed', count: 12 }
  ];
  const statusLabels = { review: 'Needs review', missing: 'Missing tags', processed: 'Processed' };
  let results = $derived(queryPage(tracks, { ...state.filters, page: state.page }));
  let selectedIds = $derived(resolveSelection(tracks, state.selection));
  let visibleSelected = $derived(results.items.filter(track => selectedIds.includes(track.id)).length);
  let pageCount = $derived(Math.max(1, Math.ceil(results.total / 12)));
  let hiddenSelected = $derived(selectedIds.length - visibleSelected);

  $effect(() => {
    document.documentElement.dataset.theme = state.theme;
    document.querySelector('meta[name="theme-color"]')?.setAttribute('content', state.theme === 'dark' ? '#102735' : '#16364a');
  });
  $effect(() => {
    const result = saveDemo(storage, $state.snapshot(state));
    storageError = result.ok ? '' : result.error;
  });

  function setFilter(key, value) {
    state.filters[key] = value;
    state.page = 1;
    notice = '';
  }
  function toggleTrack(id) {
    state.selection.ids = selectedIds.includes(id) ? selectedIds.filter(value => value !== id) : [...selectedIds, id];
    notice = '';
  }
  function selectPage() {
    state.selection.ids = [...new Set([...selectedIds, ...results.items.map(track => track.id)])];
    notice = '';
  }
  function selectAllResults() {
    state.selection.ids = [...new Set([...selectedIds, ...queryPage(tracks, { ...state.filters, pageSize: 100 }).items.map(track => track.id)])];
    notice = '';
  }
  function clearSelection() { state.selection.ids = []; notice = ''; }
  function clearFilters() {
    state.filters = { query: '', location: 'all', format: 'all', status: 'all' };
    state.page = 1;
  }
  function signIn(event) {
    event.preventDefault();
    if (username === 'demo' && password === 'demo') {
      state.authenticated = true;
      password = '';
      loginError = '';
      requestAnimationFrame(() => mainHeading?.focus());
    } else {
      loginError = 'That username or password is incorrect. For this prototype, use demo / demo.';
    }
  }
  function signOut() {
    if (accountMenu) accountMenu.open = false;
    state.authenticated = false;
    username = '';
    password = '';
    loginError = '';
    requestAnimationFrame(() => loginHeading?.focus());
  }
  function reset() {
    const theme = state.theme;
    resetDemo(storage);
    state = { ...defaultState(), authenticated: true, theme };
    if (accountMenu) accountMenu.open = false;
    notice = 'Demo reset. All 48 sample files are back to their original state.';
  }
  function duration(seconds) { return Math.floor(seconds / 60) + ':' + String(seconds % 60).padStart(2, '0'); }
  function filename(path) { return path.split('/').at(-1); }
</script>

<svelte:head><title>{state.authenticated ? 'Audio files' : 'Sign in'} · willem</title></svelte:head>

<a class="skip-link" href="#main">Skip to content</a>
<header class="app-header">
  <div class="header-inner">
    <a href="/" class="brand" aria-label="willem home"><Icon name="audio" size={26} /><span>willem</span></a>
    {#if state.authenticated}<span class="header-section">Files</span>{/if}
    <div class="header-actions">
      <button class="header-icon" type="button" onclick={() => state.theme = state.theme === 'light' ? 'dark' : 'light'} aria-label={state.theme === 'light' ? 'Switch to dark mode' : 'Switch to light mode'} title={state.theme === 'light' ? 'Switch to dark mode' : 'Switch to light mode'}>
        <Icon name={state.theme === 'light' ? 'moon' : 'sun'} />
      </button>
      {#if state.authenticated}
        <details class="account" bind:this={accountMenu}>
          <summary aria-label="Demo account menu"><Icon name="user" size={18} /><span>Demo account</span><Icon name="down" size={15} /></summary>
          <div class="account-panel">
            <p>Signed in as <strong>demo</strong></p>
            <button type="button" onclick={reset}><Icon name="reset" size={18} />Reset demo</button>
            <button type="button" onclick={signOut}><Icon name="logout" size={18} />Sign out</button>
          </div>
        </details>
      {/if}
    </div>
  </div>
</header>

{#if !state.authenticated}
  <main id="main" class="login-main">
    <section class="login-box" aria-labelledby="login-heading">
      <div class="login-mark"><Icon name="audio" size={32} /></div>
      <h1 id="login-heading" tabindex="-1" bind:this={loginHeading}>Welcome to willem</h1>
      <p class="login-intro">A little order for your music.</p>
      <form onsubmit={signIn} class="login-form">
        <div class="field">
          <label for="username">Username</label>
          <input id="username" name="username" autocomplete="username" autocapitalize="none" spellcheck="false" bind:value={username} required aria-describedby="demo-credentials" aria-invalid={loginError ? 'true' : undefined} />
        </div>
        <div class="field">
          <label for="password">Password</label>
          <input id="password" name="password" type="password" autocomplete="current-password" bind:value={password} required aria-describedby="demo-credentials" aria-invalid={loginError ? 'true' : undefined} />
        </div>
        {#if loginError}<p class="error-message" role="alert">{loginError}</p>{/if}
        <button class="primary login-submit" type="submit">Sign in <Icon name="arrow" size={18} /></button>
      </form>
      <p id="demo-credentials" class="demo-credentials">Try the prototype with <code>demo</code> / <code>demo</code>.</p>
      <div class="login-notice"><Icon name="info" size={18} /><p>This is a demo login, not real authentication.<br />No access to your music or external accounts.</p></div>
    </section>
    {#if storageError}<p class="storage-warning" role="status">{storageError}</p>{/if}
  </main>
{:else}
  <main id="main" class="workspace">
    <section class="page-heading" aria-labelledby="files-heading">
      <div>
        <h1 id="files-heading" tabindex="-1" bind:this={mainHeading}>Your audio files</h1>
        <p>Find your files. Make a selection. Take it from here.</p>
      </div>
      <span class="dataset-label"><Icon name="folder" size={17} />48 sample files</span>
    </section>

    <nav class="location-tabs" aria-label="File location">
      {#each locations as location}
        <button type="button" class:active={state.filters.location === location.value} aria-current={state.filters.location === location.value ? 'page' : undefined} onclick={() => setFilter('location', location.value)}>
          {location.label}<span class="tab-count">{location.count}</span>
        </button>
      {/each}
    </nav>

    <section class="filters" aria-label="Filter audio files">
      <div class="search-field">
        <label class="sr-only" for="search">Search audio files</label>
        <Icon name="search" size={19} />
        <input id="search" type="search" placeholder="Search title, artist, album or filename" maxlength="500" value={state.filters.query} oninput={event => setFilter('query', event.currentTarget.value)} />
      </div>
      <div class="filter-field">
        <label for="format">Format</label>
        <select id="format" value={state.filters.format} onchange={event => setFilter('format', event.currentTarget.value)}>
          <option value="all">All formats</option>
          {#each formats as format}<option value={format}>{format}</option>{/each}
        </select>
      </div>
      <div class="filter-field">
        <label for="status">Status</label>
        <select id="status" value={state.filters.status} onchange={event => setFilter('status', event.currentTarget.value)}>
          <option value="all">All statuses</option>
          <option value="review">Needs review</option><option value="missing">Missing tags</option><option value="processed">Processed</option>
        </select>
      </div>
    </section>

    {#if storageError}<p class="storage-warning" role="status"><Icon name="info" size={18} />{storageError}</p>{/if}
    {#if notice}<p class="success-message" role="status"><Icon name="check" size={18} />{notice}</p>{/if}

    <section class="file-list" aria-label="Audio files">
      <div class="selection-toolbar" class:has-selection={selectedIds.length > 0}>
        <div class="selection-summary" aria-live="polite" aria-atomic="true">
          <span class="selection-symbol"><Icon name={selectedIds.length ? 'check' : 'audio'} size={17} /></span>
          <span>{#if selectedIds.length}<strong>{selectedIds.length} {selectedIds.length === 1 ? 'track' : 'tracks'} selected</strong>{#if hiddenSelected}<span class="hidden-selection"> · {hiddenSelected} outside this page</span>{/if}{:else}Select files to get started{/if}</span>
        </div>
        <div class="selection-actions">
          <button type="button" class="text-button" onclick={selectPage} disabled={!results.items.length || visibleSelected === results.items.length}>Select page</button>
          <button type="button" class="text-button" onclick={selectAllResults} disabled={!results.total}>Select all {results.total} results</button>
          {#if selectedIds.length}<button type="button" class="text-button clear-selection" onclick={clearSelection}>Clear<span class="sr-only"> selection</span></button>{/if}
        </div>
      </div>

      {#if results.items.length}
        <table>
          <caption class="sr-only">Sample audio files. Use the checkboxes to select tracks across pages.</caption>
          <thead><tr><th scope="col" class="checkbox-cell"><span class="sr-only">Select</span></th><th scope="col" class="track-column">Track / Artist</th><th scope="col" class="album-column">Album</th><th scope="col" class="format-column">Format</th><th scope="col" class="duration-column">Time</th><th scope="col" class="status-column">Status</th></tr></thead>
          <tbody>
            {#each results.items as track (track.id)}
              <tr class:selected={selectedIds.includes(track.id)}>
                <td class="checkbox-cell"><label class="track-checkbox"><input type="checkbox" checked={selectedIds.includes(track.id)} onchange={() => toggleTrack(track.id)} aria-label={'Select ' + (track.tags.title || filename(track.path))} /></label></td>
                <td class="track-column">
                  <div class="track-title" title={track.path}>{track.tags.title || filename(track.path)}</div>
                  <div class="track-subtitle"><span class:missing-text={!track.tags.artist}>{track.tags.artist || 'Unknown artist'}</span><span class="mobile-format"> · {track.format}</span><span class="mobile-duration"> · {duration(track.duration)}</span></div>
                  <div class="mobile-album">{track.tags.album || 'No album'}</div>
                </td>
                <td class="album-column"><span class:missing-text={!track.tags.album} title={track.tags.album}>{track.tags.album || 'No album'}</span></td>
                <td class="format-column"><span class="format-label">{track.format}</span></td>
                <td class="duration-column">{duration(track.duration)}</td>
                <td class="status-column"><span class={'status-badge ' + track.status}><span class="status-dot"></span>{statusLabels[track.status]}</span></td>
              </tr>
            {/each}
          </tbody>
        </table>
      {:else}
        <div class="empty-state">
          <Icon name="search" size={28} />
          <h2>No files found</h2>
          <p>Try a different search or clear your filters.<br />Your selected tracks are still selected.</p>
          <button type="button" class="secondary" onclick={clearFilters}>Clear filters</button>
        </div>
      {/if}
    </section>

    <nav class="pagination" aria-label="File pages">
      <p aria-live="polite">{results.total ? (state.page - 1) * 12 + 1 : 0}–{Math.min(state.page * 12, results.total)} of {results.total} files</p>
      <div class="page-controls">
        <button type="button" class="page-button" aria-label="Previous page" onclick={() => state.page -= 1} disabled={state.page <= 1}><Icon name="left" size={18} /><span>Previous</span></button>
        <span class="page-position" aria-live="polite">Page {state.page} of {pageCount}</span>
        <button type="button" class="page-button" aria-label="Next page" onclick={() => state.page += 1} disabled={state.page >= pageCount}><span>Next</span><Icon name="right" size={18} /></button>
      </div>
    </nav>
    <div class="workspace-note"><p>48 synthetic tracks. Matching and tag editing arrive in the next step.</p><button type="button" class="text-button" onclick={reset}><Icon name="reset" size={15} />Reset demo</button></div>
  </main>
{/if}

<footer class="prototype-notice"><Icon name="info" size={16} /><span>Prototype — simulated data. No real files are changed.</span></footer>
