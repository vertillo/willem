<script>
  import { tick } from 'svelte';
  let { track, cover = undefined, large = false, label = 'Album cover', showLoadError = false } = $props();
  let art = $derived(cover === undefined ? track?.cover : cover);
  let group = $derived(Math.floor(((Number(track?.id?.replace(/\D/g,'')) || 1) - 1) / 8) % 6);
  let initials = $derived((track?.tags?.album || 'No cover').split(' ').slice(0,2).map(t=>t[0]).join(''));
  let failedSource = $state('');
  let source = $derived(art?.thumbnailUrl || art?.dataUrl);
  let unavailable = $derived(showLoadError && !!source && failedSource === source);
  let ratio = $state(1);
  let failedPopupSources = $state([]);
  let popupSource = $derived([art?.dataUrl, art?.thumbnailUrl].find(url => url && !failedPopupSources.includes(url)));
  let open = $state(false), dialog = $state(), trigger = $state();
  async function show() {
    failedPopupSources = [];
    ratio = art.width && art.height ? art.width / art.height : 1;
    open = true;
    await tick();
    dialog?.showModal();
  }
  function close() {
    open = false;
    trigger?.focus({ preventScroll: true });
  }
</script>

{#if art && !unavailable}
  <button type="button" class="artwork art-{group}" class:large bind:this={trigger}
    aria-label={'View ' + label.toLowerCase()} onclick={show}>
    <img src={source} alt="" loading="lazy" onerror={() => { failedSource = source; }} />
  </button>
  {#if open}
    <dialog class="cover-dialog" aria-label={label} bind:this={dialog} onclose={close}>
      {#if popupSource}
        {#key popupSource}
          <img src={popupSource} alt={label} style:--cover-ratio={ratio}
            onload={event => {
              const img = event.currentTarget;
              if (img.naturalHeight) ratio = img.naturalWidth / img.naturalHeight;
            }}
            onerror={event => { failedPopupSources = [...failedPopupSources, event.currentTarget.getAttribute('src')]; }}/>
        {/key}
      {:else}
        <p class="message error" role="status">Cover could not be loaded.</p>
      {/if}
      <button onclick={()=>dialog.close()}>Close</button>
    </dialog>
  {/if}
{:else}
  <div class="artwork art-{group}" class:large aria-label={unavailable ? 'Cover unavailable' : 'No embedded cover'}><span>{initials}</span></div>
  {#if unavailable}<span class="small">Cover could not be loaded</span>{/if}
{/if}
