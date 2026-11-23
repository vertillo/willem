<script>
  import { onMount, tick } from 'svelte';
  import Workspace from './Workspace.svelte';
  import Icon from '../components/Icon.svelte';
  import { createAPI } from './api.js';
  import { syncResetPreferences } from './workspace.js';

  let theme = $state('light');
  let session = $state(null);
  let password = $state('');
  let error = $state('');
  let busy = $state(true);
  let resetStatus = $state(null);
  let resetError = $state('');
  let checkingReset = false;
  let resetStarting = $state(false);
  const api = createAPI(() => session?.csrfToken);
  const stayingInReset = $derived(resetStatus && ['cleaning', 'cleanup_failed', 'checking'].includes(resetStatus.phase));
  const systemTheme = () => matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';

  async function readSession() {
    const response = await fetch('/api/session');
    if (response.status === 401) return null;
    if (!response.ok) throw new Error('The service is temporarily unavailable.');
    return response.json();
  }

  async function acceptSession(next) {
    if (!next) {
      session = null;
      resetStatus = null;
      return;
    }
    const generation = next.resetGeneration ?? 0;
    const changed = syncResetPreferences(generation);
    if (changed || (session && session.resetGeneration !== generation)) {
      theme = systemTheme();
      history.replaceState(null, '', '/inbox');
    }
    if (generation > 0) {
      try {
        resetStatus = await api.resetState();
        resetError = '';
      } catch {
        resetStatus = { phase: 'checking' };
        resetError = 'The reset status could not be loaded. Try again.';
      }
    } else resetStatus = null;
    session = next;
  }

  async function checkReset() {
    if (checkingReset) return;
    checkingReset = true;
    try {
      await acceptSession(await readSession());
    } catch {
      resetStatus = { phase: 'checking' };
      resetError = 'The reset status could not be loaded. Try again.';
    } finally { checkingReset = false; }
  }

  async function startReset(confirmation) {
    if (resetStarting) return;
    resetStarting = true;
    const generation = session.resetGeneration ?? 0;
    try {
      try {
        resetStatus = await api.resetWorkspace(confirmation, generation);
      } catch (err) {
        if (err.status && err.status < 500 && err.status !== 403) throw err;
        const next = await readSession().catch(() => null);
        if (!next || (next.resetGeneration === generation && !stayingInReset)) throw err;
        await acceptSession(next);
        return;
      }
      await checkReset();
      if (stayingInReset) {
        await tick();
        document.querySelector('#reset-status-title')?.focus();
      }
    } finally { resetStarting = false; }
  }

  async function retryReset() {
    resetError = '';
    try { await startReset('RESET'); }
    catch (err) { resetError = err.message; }
  }

  $effect(() => {
    if (resetStatus?.phase !== 'cleaning') return;
    const timer = setInterval(checkReset, 1000);
    return () => clearInterval(timer);
  });

  onMount(async () => {
    let savedTheme;
    try { savedTheme = localStorage.getItem('willem-theme'); } catch {}
    theme = savedTheme === 'light' || savedTheme === 'dark'
      ? savedTheme
      : systemTheme();
    try {
      await acceptSession(await readSession());
    } catch {
      error = 'The service is temporarily unavailable.';
    } finally {
      busy = false;
    }
  });

  $effect(() => {
    document.documentElement.dataset.theme = theme;
  });

  function toggleTheme() {
    theme = theme === 'light' ? 'dark' : 'light';
    try { localStorage.setItem('willem-theme', theme); } catch {}
  }

  async function signIn(event) {
    event.preventDefault();
    if (busy) return;
    busy = true;
    error = '';
    try {
      const response = await fetch('/api/session', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ password }),
      });
      const data = await response.json();
      if (!response.ok) {
        error = data.message || 'Could not sign in. Try again.';
        return;
      }
      await acceptSession(data);
      password = '';
    } catch {
      error = 'The service is temporarily unavailable.';
    } finally {
      busy = false;
    }
  }

  async function signOut() {
    error = '';
    try {
      const response = await fetch('/api/session', {
        method: 'DELETE',
        headers: { 'X-CSRF-Token': session.csrfToken },
      });
      if (response.ok || response.status === 401) session = null;
      else error = 'Could not sign out. Try again.';
    } catch {
      error = 'Could not sign out. Try again.';
    }
  }
</script>

<svelte:head><title>{session ? 'Inbox' : 'Sign in'} · willem</title></svelte:head>
<a class="skip-link" href="#main">Skip to content</a>

{#if session && stayingInReset}
  <main id="main" class="workspace reset-status">
    <section class="surface" aria-labelledby="reset-status-title">
      <h1 id="reset-status-title" tabindex="-1">{resetStatus.phase === 'cleanup_failed' ? 'Willem could not finish resetting' : 'Resetting Willem'}</h1>
      {#if resetStatus.phase === 'cleaning'}
        <p role="status">Clearing saved state. The library scan will start when the reset is complete.</p>
      {:else if resetStatus.phase === 'cleanup_failed'}
        <p>Saved state is cleared. Finish cleanup to reopen the workspace.</p>
        <button class="primary" disabled={resetStarting} onclick={retryReset}>Retry reset</button>
      {:else}
        <button class="primary" onclick={checkReset}>Check reset status</button>
      {/if}
      {#if resetError}<p class="error" role="alert">{resetError}</p>{/if}
    </section>
  </main>
{:else if session}
  {#key session.resetGeneration}
    <Workspace {session} {theme} onTheme={toggleTheme} onLock={signOut} onReset={startReset} onExpired={() => session = null} error={error}/>
  {/key}
{:else}
<main id="main" class="login-page">
  <div class="login-brand"><Icon name="audio" size={32} /><span>willem</span></div>
  <button class="theme-login icon-button" aria-label="Toggle color theme" onclick={toggleTheme}>
    <Icon name={theme === 'light' ? 'moon' : 'sun'} />
  </button>
  <section class="login-form">
      <h1>Your music.<br />A little more in order.</h1>
      <p>A personal workspace for your music library.</p>
      <form onsubmit={signIn}>
        <label for="password">Password</label>
        <input id="password" type="password" autocomplete="current-password" bind:value={password}
          required aria-invalid={!!error} aria-describedby={error ? 'login-error' : undefined} />
        {#if error}<p id="login-error" class="error" role="alert">{error}</p>{/if}
        <button class="primary" type="submit" disabled={busy}>
          Open your library <Icon name="arrow" size={18} />
        </button>
      </form>
  </section>
</main>
{/if}
