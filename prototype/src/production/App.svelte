<script>
  import { onMount, tick } from 'svelte';
  import Icon from '../components/Icon.svelte';

  let theme = $state('light');
  let session = $state(null);
  let password = $state('');
  let error = $state('');
  let busy = $state(true);
  let heading = $state(null);

  onMount(async () => {
    let savedTheme;
    try { savedTheme = localStorage.getItem('willem-theme'); } catch {}
    theme = savedTheme === 'light' || savedTheme === 'dark'
      ? savedTheme
      : matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    try {
      const response = await fetch('/api/session');
      if (response.ok) session = await response.json();
      else if (response.status !== 401) error = 'The service is temporarily unavailable.';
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
      session = data;
      password = '';
      await tick();
      heading?.focus();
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
      else error = 'Could not lock the library. Try again.';
    } catch {
      error = 'Could not lock the library. Try again.';
    }
  }
</script>

<svelte:head><title>{session ? 'Inbox' : 'Sign in'} · willem</title></svelte:head>
<a class="skip-link" href="#main">Skip to content</a>

<main id="main" class="login-page">
  <div class="login-brand"><Icon name="audio" size={32} /><span>willem</span></div>
  <button class="theme-login icon-button" aria-label="Toggle color theme" onclick={toggleTheme}>
    <Icon name={theme === 'light' ? 'moon' : 'sun'} />
  </button>
  <section class="login-form">
    {#if session}
      <h1 tabindex="-1" bind:this={heading}>Inbox</h1>
      {#if error}<p class="error" role="alert">{error}</p>{/if}
      <button onclick={signOut}><Icon name="logout" size={17} />Lock library</button>
    {:else}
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
    {/if}
  </section>
</main>
