<script>
  import { untrack } from 'svelte';
  import Icon from './Icon.svelte';
  import { providers } from '../lib/demo.js';
  import { validatePattern } from '../lib/preview.js';
  let { settings,scenario,onSave,onScenario,onReset,onScan }=$props();
  let pattern=$state(untrack(()=>settings.pattern)),enabled=$state(untrack(()=>[...settings.providers]));
  let validation=$derived(validatePattern(pattern));
  const scenarios=['normal','no match','provider unavailable','load error','partial failure','name conflict','near undo quota','expired undo','external change'];
</script>
<section class="surface settings"><h1>Settings</h1><p class="muted">Shape how your music is organized.</p>
  <form onsubmit={e=>{e.preventDefault();if(validation.ok)onSave({pattern,providers:enabled});}}>
    <div class="settings-section"><h2>File naming</h2><label for="rename-pattern">Rename pattern</label><input id="rename-pattern" bind:value={pattern} maxlength="250" aria-invalid={!validation.ok} aria-describedby="pattern-help"/><p id="pattern-help" class="small">Available: {'{artist}'}, {'{title}'}, {'{albumartist}'}, {'{album}'}, {'{year}'}, {'{track}'}, {'{disc}'}. Destination: /music/, no subfolders.</p>{#if !validation.ok}<p class="error" role="alert">{validation.error}</p>{:else}<p class="pattern-example">Example: {pattern.replace(/\{artist\}/g,'Harbor Echo').replace(/\{title\}/g,'City Lights').replace(/\{albumartist\}/g,'Harbor Echo').replace(/\{album\}/g,'Neon Routes').replace(/\{year\}/g,'2024').replace(/\{track\}/g,'1').replace(/\{disc\}/g,'1')}.flac</p>{/if}</div>
    <div class="settings-section"><h2>Metadata sources</h2><p class="small">{onScan ? 'Disabling a source removes it from new searches.' : 'All sources are simulated. Disabling a source removes it from new searches.'}</p><div class="provider-options">{#each providers as provider}<label class="checkbox-line"><input type="checkbox" checked={enabled.includes(provider)} onchange={e=>enabled=e.currentTarget.checked?[...enabled,provider]:enabled.filter(p=>p!==provider)}/><span class="source-label"><Icon name={provider} size={16}/>{provider}</span>{#if !onScan}<span class="small">Demo</span>{/if}</label>{/each}</div></div>
    <button class="primary" disabled={!validation.ok}>Save settings</button>
  </form>
  {#if onScan}
    <section class="settings-section"><h2>Library scan</h2><button onclick={onScan}>Scan folders</button></section>
  {:else}
  <section class="settings-section scenarios"><h2>Demo scenarios</h2><p class="small">Explore edge cases using synthetic data. These are prototype controls, not production settings.</p><label for="demo-scenario">Scenario</label><select id="demo-scenario" value={scenario} onchange={e=>onScenario(e.currentTarget.value)}>{#each scenarios as option}<option>{option}</option>{/each}</select><p class="small">Choose a scenario, then return to Inbox. Drafts remain until you reset.</p><button onclick={onReset}>Reset demo</button></section>
  {/if}
</section>
