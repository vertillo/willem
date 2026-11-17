<script>
  let { track, cover = undefined, large = false } = $props();
  let art = $derived(cover === undefined ? track?.cover : cover);
  let group = $derived(Math.floor(((Number(track?.id?.replace(/\D/g,'')) || 1) - 1) / 8) % 6);
  let initials = $derived((track?.tags?.album || 'No cover').split(' ').slice(0,2).map(t=>t[0]).join(''));
</script>
<div class="artwork art-{group}" class:large aria-label={art ? 'Embedded cover preview' : 'No embedded cover'}>
  {#if art}<img src={art.dataUrl} alt="Album cover" />{:else}<span>{initials}</span>{/if}
</div>
