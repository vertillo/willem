<script>
  import { onMount, tick, untrack } from 'svelte';
  import { getWindow } from '../lib/window.js';
  import Artwork from './Artwork.svelte';
  import Icon from './Icon.svelte';
  let { readRange, filters, selection, list, onFilters, onSelection, onList, onOpenTrack, onEditSelection, onFindMatches, allIds = [], scale = false, scenario = 'normal', refreshKey = 0 } = $props();
  let box = $state(), height = $state(470), rowHeight = $state(64), total = $state(0);
  let scrollTop = $state(untrack(()=>list.scrollTop || 0)), loaded = $state(untrack(()=>list.loadedCount || 12));
  let cache = $state([]), cacheOffset = $state(0), loading = $state(false), error = $state('');
  let request = 0, retry = $state(0), lastFilter = '';
  let count = $derived(scale ? total : Math.min(total, loaded));
  let windowRange = $derived(getWindow({ scrollTop, viewportHeight: height, rowHeight, count }));
  let visible = $derived(cache.map((track,i)=>({ track, index: cacheOffset+i })).filter(row=>row.index>=windowRange.start && row.index<windowRange.end));
  let hidden = $derived(selection.ids.filter(id=>!allIds.includes(id)).length);
  const labels = { review:'Needs review', missing:'Missing tags', processed:'Processed' };
  function duration(n) { return Math.floor(n/60)+':'+String(n%60).padStart(2,'0'); }
  function toggle(id) { onSelection(selection.ids.includes(id) ? selection.ids.filter(x=>x!==id) : [...selection.ids,id]); }
  async function fetchRows(offset, limit, reset = false) {
    const token = ++request; loading = true; error = '';
    try {
      await new Promise(resolve=>setTimeout(resolve,120));
      if (scenario === 'load error' && retry === 0) throw new Error('The next tracks could not be loaded. Try again.');
      const result = await readRange({ ...filters, offset, limit });
      if (token !== request) return;
      total = result.total; cache = result.items; cacheOffset = offset;
      if (reset) {
        await tick();
        if (token === request && box && box.clientHeight) box.scrollTop = scrollTop;
      }
    } catch (e) { if (token === request) error = e.message; }
    finally { if (token === request) loading = false; }
  }
  $effect(() => {
    const filterKey = JSON.stringify(filters); refreshKey; scenario; retry;
    untrack(() => {
      if (lastFilter && lastFilter !== filterKey) {
        scrollTop = 0;
        loaded = 12;
        total = 0;
        cache = [];
        if (box) box.scrollTop = 0;
      }
      lastFilter=filterKey;
      const offset = Math.max(0,Math.floor(scrollTop/rowHeight)-6);
      fetchRows(offset,Math.min(96,Math.max(12,Math.ceil(height/rowHeight)+12)),true);
    });
  });
  $effect(() => {
    const {start,end}=windowRange;
    if (total && !loading && !error && (start<cacheOffset || end>cacheOffset+cache.length))
      untrack(()=>fetchRows(start,Math.max(12,end-start)));
  });
  function scrolled(event) {
    scrollTop = event.currentTarget.scrollTop;
    if (!scale && scrollTop+height >= loaded*rowHeight-100 && loaded<total) loaded=Math.min(total,loaded+12);
    onList({scrollTop,loadedCount:loaded});
  }
  function more() {
    if(scale) { box.scrollTop=Math.min((total-1)*rowHeight,scrollTop+height); return; }
    loaded=Math.min(total,loaded+12); onList({scrollTop,loadedCount:loaded});
  }
  onMount(()=>{
    const measure=()=>{height=box.clientHeight;rowHeight=matchMedia('(max-width:760px)').matches?80:64;};
    const observer=new ResizeObserver(measure);observer.observe(box);measure();box.scrollTop=scrollTop;
    return ()=>{observer.disconnect();request++;};
  });
</script>
<section class="library" aria-label="Music library">
  <div class="library-heading"><div class="library-symbol"><Icon name="folder" size={32}/></div><div><h1 tabindex="-1">Music library</h1><p>{total.toLocaleString()} tracks · Your whole collection</p></div></div>
  {#if scale}<p class="message">Scale preview · 100,000 synthetic rows generated on demand. Read-only; return to the regular demo to edit tracks.</p>{/if}
  <div class="filter-tabs" aria-label="Track status">
    {#each [['all','All music'],['review','Needs review'],['missing','Missing tags'],['processed','Processed']] as [value,label]}
      <button class:active={filters.status===value} aria-pressed={filters.status===value} onclick={()=>onFilters('status',value)} disabled={scale}>{label}</button>
    {/each}
  </div>
  <div class="filters">
    <div class="search-field"><Icon name="search" size={18}/><input id="library-search" name="query" aria-label="Search music" type="search" placeholder="Search title, artist, album or filename" maxlength="500" value={filters.query} oninput={e=>onFilters('query',e.currentTarget.value)} disabled={scale}/></div>
    <select id="library-format" name="format" aria-label="Format" value={filters.format} onchange={e=>onFilters('format',e.currentTarget.value)} disabled={scale}><option value="all">All formats</option>{#each ['MP3','FLAC','M4A','OGG','OPUS','WAV','AIFF'] as f}<option>{f}</option>{/each}</select>
    <select id="library-location" name="location" aria-label="Location" value={filters.location} onchange={e=>onFilters('location',e.currentTarget.value)} disabled={scale}><option value="all">All locations</option><option value="incoming">Inbox</option><option value="destination">Processed</option></select>
  </div>
  <div class="selection-bar"><div aria-live="polite"><strong>{selection.ids.length ? selection.ids.length+' selected' : 'Select tracks to get started'}</strong>{#if hidden}<span class="muted"> · {hidden} outside this filter</span>{/if}</div>
    <div class="selection-options"><button class="text-button" disabled={scale||loading||!!error||!count} onclick={()=>onSelection([...new Set([...selection.ids,...allIds.slice(0,count)])])}>Select loaded</button><button class="text-button" disabled={scale||!allIds.length} onclick={()=>onSelection([...new Set([...selection.ids,...allIds])])}>Select all {allIds.length}</button>{#if selection.ids.length}<button class="text-button" onclick={()=>onSelection([])}>Clear</button>{/if}</div>
  </div>
  {#if selection.ids.length}<div class="bulk-actions"><button class="primary" onclick={onFindMatches}><Icon name="search" size={16}/>Find matches</button><button onclick={onEditSelection}>Edit tags</button></div>{/if}
  <div class="track-scroll" role="region" bind:this={box} onscroll={scrolled} data-cache-size={cache.length} aria-label="Track list">
    <table aria-rowcount={total+1}><caption class="sr-only">Music tracks. Open a title to edit or select checkboxes for bulk actions.</caption>
      <thead><tr><th class="check-col"><span class="sr-only">Select</span></th><th class="title-col">Title</th><th class="album-col">Album</th><th class="time-col">Time</th><th class="status-col">Status</th></tr></thead>
      <tbody>
        {#if windowRange.paddingTop}<tr aria-hidden="true" class="spacer"><td colspan="5" style:height={windowRange.paddingTop+'px'}></td></tr>{/if}
        {#each visible as {track,index} (track.id)}
          <tr data-track-id={track.id} class:selected={selection.ids.includes(track.id)} aria-rowindex={index+2}>
            <td class="check-col"><label class="check-target"><input type="checkbox" aria-label={'Select '+(track.tags.title||track.path.split('/').at(-1))} checked={selection.ids.includes(track.id)} onchange={()=>toggle(track.id)} disabled={scale}/></label></td>
            <td><div class="track-info"><Artwork {track}/><div class="track-copy"><button id={'track-link-'+track.id} class="track-link" title={track.tags.title||track.path} onclick={()=>onOpenTrack(track.id)} disabled={scale}>{track.tags.title||track.path.split('/').at(-1)}</button><span>{track.tags.artist||'Unknown artist'}<span class="phone-meta"> · {track.format}</span></span></div></div></td>
            <td class="album-col"><span title={track.tags.album}>{track.tags.album||'No album'}</span></td><td class="time-col">{duration(track.duration)}</td><td class="status-col"><span class={'status '+track.status}>{labels[track.status]}</span></td>
          </tr>
        {/each}
        {#if windowRange.paddingBottom}<tr aria-hidden="true" class="spacer"><td colspan="5" style:height={windowRange.paddingBottom+'px'}></td></tr>{/if}
      </tbody>
    </table>
    {#if !total&&!loading&&!error}<div class="empty"><Icon name="search" size={26}/><h2>No tracks found</h2><p>Try a different search or clear your filters.</p><button onclick={()=>onFilters('reset','')}>Clear filters</button></div>{/if}
  </div>
  <div class="list-footer" aria-live="polite">{#if error}<p class="error">{error}</p><button onclick={()=>retry++}>Retry loading</button>{:else if loading}<span>Loading tracks…</span>{:else}<span>{scale ? total.toLocaleString()+' logical rows · bounded cache' : Math.min(loaded,total)+' of '+total+' tracks loaded'}</span>{#if loaded<total||scale}<button onclick={more}>Load more</button>{:else}<span>End of library</span>{/if}{/if}</div>
</section>
