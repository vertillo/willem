<script>
  import { tick } from 'svelte';
  let { track, cover = undefined, large = false, label = 'Album cover' } = $props();
  let art = $derived(cover === undefined ? track?.cover : cover);
  let group = $derived(Math.floor(((Number(track?.id?.replace(/\D/g,'')) || 1) - 1) / 8) % 6);
  let initials = $derived((track?.tags?.album || 'No cover').split(' ').slice(0,2).map(t=>t[0]).join(''));
  let open = $state(false), dialog = $state(), trigger = $state();
  async function show() {
    open = true;
    await tick();
    dialog?.showModal();
  }
  function close() {
    open = false;
    trigger?.focus({ preventScroll: true });
  }
</script>

{#if art}
  <button type="button" class="artwork art-{group}" class:large bind:this={trigger}
    aria-label={'View ' + label.toLowerCase()} onclick={show}>
    <img src={art.dataUrl} alt="" />
  </button>
  {#if open}
    <dialog class="cover-dialog" aria-label={label} bind:this={dialog} onclose={close}>
      <img src={art.dataUrl} alt={label} style:--cover-ratio={art.width / art.height} />
      <button onclick={()=>dialog.close()}>Close</button>
    </dialog>
  {/if}
{:else}
  <div class="artwork art-{group}" class:large aria-label="No embedded cover"><span>{initials}</span></div>
{/if}
