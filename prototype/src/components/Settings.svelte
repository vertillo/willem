<script>
  import { untrack } from 'svelte';
  import Icon from './Icon.svelte';
  import { providers } from '../lib/demo.js';
  import { validatePattern } from '../lib/preview.js';
  let { settings,scenario,onSave,onScenario,onReset,production=false }=$props();
  let pattern=$state(untrack(()=>settings.pattern)),enabled=$state(untrack(()=>[...settings.providers]));
  let maxPixels=$state(untrack(()=>settings.downloadedCoverMaxPixels));
  $effect(() => {
    pattern = settings.pattern;
    enabled = [...settings.providers];
    maxPixels = settings.downloadedCoverMaxPixels;
  });
  let resetDialog = $state(), resetButton = $state();
  let confirmation = $state('');
  let resetting = $state(false);
  let resetError = $state('');

  function openReset() {
    confirmation = '';
    resetError = '';
    resetDialog.showModal();
  }

  async function confirmReset(event) {
    event.preventDefault();
    if (resetting || confirmation !== 'RESET') return;
    resetting = true;
    resetError = '';
    try {
      await onReset(confirmation);
      resetDialog?.close();
    } catch (err) { resetError = err.message; }
    finally { resetting = false; }
  }

  let validation=$derived(validatePattern(pattern));
  const scenarios=['normal','no match','provider unavailable','load error','partial failure','name conflict','near undo quota','expired undo','external change'];
</script>
<section class="surface settings"><h1>Settings</h1><p class="muted">Shape how your music is organized.</p>
  <form onsubmit={e=>{e.preventDefault();if(validation.ok)onSave({pattern,providers:enabled,...(production ? {downloadedCoverMaxPixels: maxPixels} : {})});}}>
    <div class="settings-section"><h2>File naming</h2><label for="rename-pattern">Rename pattern</label><input id="rename-pattern" bind:value={pattern} maxlength="250" aria-invalid={!validation.ok} aria-describedby="pattern-help"/><p id="pattern-help" class="small">Available: {'{artist}'}, {'{title}'}, {'{albumartist}'}, {'{album}'}, {'{year}'}, {'{track}'}, {'{disc}'}. Destination: /music/, no subfolders.</p>{#if !validation.ok}<p class="error" role="alert">{validation.error}</p>{:else}<p class="pattern-example">Example: {pattern.replace(/\{artist\}/g,'Harbor Echo').replace(/\{title\}/g,'City Lights').replace(/\{albumartist\}/g,'Harbor Echo').replace(/\{album\}/g,'Neon Routes').replace(/\{year\}/g,'2024').replace(/\{track\}/g,'1').replace(/\{disc\}/g,'1')}.flac</p>{/if}</div>
    <div class="settings-section"><h2>Metadata sources</h2><p class="small">{production ? 'Disabling a source removes it from new searches.' : 'All sources are simulated. Disabling a source removes it from new searches.'}</p><div class="provider-options">{#each providers as provider}<label class="checkbox-line"><input type="checkbox" checked={enabled.includes(provider)} onchange={e=>enabled=e.currentTarget.checked?[...enabled,provider]:enabled.filter(p=>p!==provider)}/><span class="source-label"><Icon name={provider} size={16}/>{provider}</span>{#if !production}<span class="small">Demo</span>{/if}</label>{/each}</div></div>
    {#if production}<div class="settings-section"><h2>Downloaded covers</h2>
      <label for="cover-max-pixels">Maximum side (pixels)</label><input id="cover-max-pixels" type="number" min="1" max="4096" step="1" bind:value={maxPixels} required/>
      <p class="small">Larger downloaded covers are resized to fit.</p>
    </div>{/if}
    <div class="cover-actions">
      <button class="primary" disabled={!validation.ok}>Save settings</button>
    </div>
  </form>
  {#if production}
    <section class="settings-section">
      <h2>Reset Willem</h2>
      <p class="muted">Erase preferences, drafts, history and undo records. Willem will rebuild its index from your audio files.</p>
      <button class="reset-action" type="button" bind:this={resetButton} onclick={openReset}>Reset Willem…</button>
    </section>
    <dialog class="reset-dialog" bind:this={resetDialog} aria-labelledby="reset-willem-title"
      oncancel={event => { if (resetting) event.preventDefault(); }} onclose={() => resetButton?.focus()}>
      <h2 id="reset-willem-title">Reset Willem?</h2>
      <p>Willem will clear its saved state and scan your folders again.</p>
      <ul>
        <li>Preferences, column layout and selections</li>
        <li>Drafts, reviews and notifications</li>
        <li>Operation history and undo records</li>
      </ul>
      <p><strong>Your audio files, their locations and previously written tags and covers stay as they are.</strong></p>
      <form onsubmit={confirmReset}>
        <label for="reset-confirmation">Type RESET to confirm.</label>
        <input id="reset-confirmation" type="text" bind:value={confirmation} autocomplete="off" spellcheck="false" disabled={resetting}>
        {#if resetError}<p class="error" role="alert">{resetError}</p>{/if}
        <div class="cover-actions">
          <button type="button" disabled={resetting} onclick={() => resetDialog.close()}>Cancel</button>
          <button class="reset-confirm" type="submit" disabled={confirmation !== 'RESET' || resetting}>{resetting ? 'Resetting…' : 'Reset Willem'}</button>
        </div>
      </form>
    </dialog>
  {/if}
  {#if !production}
  <section class="settings-section scenarios"><h2>Demo scenarios</h2><p class="small">Explore edge cases using synthetic data. These are prototype controls, not production settings.</p><label for="demo-scenario">Scenario</label><select id="demo-scenario" value={scenario} onchange={e=>onScenario(e.currentTarget.value)}>{#each scenarios as option}<option>{option}</option>{/each}</select><p class="small">Choose a scenario, then return to Inbox. Drafts remain until you reset.</p><button onclick={onReset}>Reset demo</button></section>
  {/if}
</section>
