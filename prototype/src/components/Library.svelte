<script>
  import { onMount, tick, untrack } from 'svelte';
  import { audioFormats, nearestTrackId } from '../lib/library.js';
  import { getWindow, planRowRange } from '../lib/window.js';
  import Artwork from './Artwork.svelte';
  import Icon from './Icon.svelte';
  let { readRange, page, filters, sort, direction, reviewById, selection, list, onFilters, onSelection, onList, onEditTrack, onFindTrack, onEditSelection, onFindMatches, allIds = [], scale = false, scenario = 'normal', refreshKey = 0, busy, onMove,
    remoteTotal = null, onToggle, onSelectAll, onScan, scanning = false, selectionLocked = false } = $props();
  let box = $state(), height = $state(470), rowHeight = $state(matchMedia('(max-width:760px)').matches ? 80 : 64);
  let remote = $derived(remoteTotal !== null);
  let total = $derived(remote ? remoteTotal : scale ? 100000 : allIds.length);
  let selectedCount = $derived(remote ? selection.selected : selection.ids.length);
  let inbox = $derived(page === 'inbox' && !scale);
  let title = $derived(scale ? 'Scale preview' : inbox ? 'Inbox' : 'Music library');
  let scrollTop = $state(untrack(()=>list.scrollTop || 0)), loaded = $state(untrack(()=>list.loadedCount || 12));
  let cache = $state([]), cacheOffset = $state(0), loading = $state(false), error = $state('');
  let request = 0, retry = $state(0), lastFilter = '';
  let priorIds = [], restoring = false, visibleBox = true;
  let count = $derived(remote || scale ? total : Math.min(total, loaded));
  let windowRange = $derived(getWindow({ scrollTop, viewportHeight: height, rowHeight, count }));
  let visible = $derived(remote
    ? Array.from({ length: windowRange.end - windowRange.start }, (_, position) => {
      const index = windowRange.start + position;
      return { track: cache[index - cacheOffset], index };
    })
    : cache.map((track, i) => ({ track, index: cacheOffset + i })).filter(row => row.index >= windowRange.start && row.index < windowRange.end));
  let hidden = $derived(remote ? selection.outsideFilter : selection.ids.filter(id=>!allIds.includes(id)).length);
  let selectedHere = $derived(selectedCount - hidden);
  let allSelected = $derived(total > 0 && selectedHere === total);
  const dateFormatter = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' });
  function formattedDate(value) { return value ? dateFormatter.format(new Date(value)) : '—'; }
  function selectResults(checked) {
    if (remote) onSelectAll(checked);
    else if (checked) onSelection([...new Set([...selection.ids, ...allIds])]);
    else onSelection(selection.ids.filter(id => !allIds.includes(id)));
  }
  const labels = $derived({ review:'Needs review', ready:'Ready to move', blocked:'Blocked' });
  function duration(n) { if (!n) return '—'; return Math.floor(n/60)+':'+String(n%60).padStart(2,'0'); }
  function toggle(id) { if(selectionLocked) return; if(remote){ onToggle(id); return; } onSelection(selection.ids.includes(id) ? selection.ids.filter(x=>x!==id) : [...selection.ids,id]); }
  function recordPosition() {
    onList({ scrollTop, loadedCount: loaded, anchorId: (remote ? cache[Math.floor(scrollTop / rowHeight) - cacheOffset]?.id : allIds[Math.floor(scrollTop / rowHeight)]) ?? null,
      anchorOffset: Math.round(scrollTop % rowHeight) });
  }

  function positionFor(ids, previous, filterChanged) {
    if (filterChanged) return 0;
    const index = ids.indexOf(nearestTrackId(previous, ids, list.anchorId));
    return index < 0 ? Math.min(scrollTop, Math.max(0, (ids.length - 1) * rowHeight))
      : index * rowHeight + (list.anchorOffset || 0);
  }

  async function fetchRows(offset, limit, restore = false) {
    const token = ++request;
    loading = true;
    error = '';
    try {
      if (!remote) await new Promise(resolve => setTimeout(resolve, 120));
      if (scenario === 'load error' && retry === 0) throw new Error('The next tracks could not be loaded. Try again.');
      function accept(result) {
        if (token !== request) return false;
        if (!remote || restore && restoring || !result.total) return true;
        const { start, end } = windowRange;
        const resultEnd = offset + result.items.length;
        const covered = start >= cacheOffset && end <= cacheOffset + cache.length;
        return covered ? offset <= start && resultEnd >= end : offset < end && resultEnd > start;
      }
      const result = await readRange({ offset, limit }, accept);
      if (!result || !accept(result)) return;
      cache = result.items;
      cacheOffset = offset;
      if (restore && restoring && box?.clientHeight) {
        await tick();
        if (token === request && restoring && box?.clientHeight) {
          box.scrollTop = scrollTop;
          scrollTop = box.scrollTop;
          recordPosition();
        }
      }
    } catch (e) {
      if (token === request) error = e.message;
    } finally {
      if (token === request) { restoring = false; loading = false; }
    }
  }

  function fetchAtPosition(restore) {
    const { start, end } = windowRange;
    if (remote) {
      const target = total ? start : Math.max(0, Math.floor(scrollTop / rowHeight) - 6);
      const range = planRowRange({ start: target, end: total ? end : target }, total || target + 100);
      void fetchRows(range.offset, range.limit, restore);
    } else {
      void fetchRows(start, Math.max(12, end - start), restore);
    }
  }

  $effect(() => {
    const filterKey = JSON.stringify([filters, sort, direction]); refreshKey; scenario; retry;
    const currentIds = allIds;
    untrack(() => {
      const reset = lastFilter && lastFilter !== filterKey;
      if (reset) {
        loaded = 12;
        cache = [];
        cacheOffset = 0;
      }
      if (remote) {
        scrollTop = reset ? 0 : list.scrollTop;
        if (reset && box) box.scrollTop = 0;
      }
      else if (!scale) {
        scrollTop = positionFor(currentIds, priorIds, reset);
        loaded = Math.min(Math.max(12, currentIds.length), Math.max(loaded, Math.ceil((scrollTop + height) / rowHeight) + 1));
      }
      priorIds = [...currentIds];
      lastFilter = filterKey;
      restoring = true;
      fetchAtPosition(true);
    });
  });

  $effect(() => {
    const { start, end } = windowRange;
    if (!total || loading || error) return;
    if (remote) {
      const range = planRowRange({ start, end }, total, cacheOffset, cache.length);
      if (range) untrack(() => fetchRows(range.offset, range.limit));
    } else if (start < cacheOffset || end > cacheOffset + cache.length) {
      untrack(() => fetchRows(start, Math.max(12, end - start)));
    }
  });

  function stopRestore() { restoring = false; }

  function scrolled(event) {
    if (restoring || !event.currentTarget.clientHeight) return;
    scrollTop = event.currentTarget.scrollTop;
    if (!remote && !scale && scrollTop + height >= loaded * rowHeight - 100 && loaded < total) loaded = Math.min(total, loaded + 12);
    recordPosition();
  }

  function more() {
    if (remote || scale) { box.scrollTop = Math.min((total - 1) * rowHeight, scrollTop + height); return; }
    loaded = Math.min(total, loaded + 12);
    recordPosition();
  }

  onMount(() => {
    const observer = new ResizeObserver(() => {
      const size = box.clientHeight;
      if (!size) { visibleBox = false; return; }
      const next = matchMedia('(max-width:760px)').matches ? 80 : 64;
      const restore = !visibleBox || next !== rowHeight || (restoring && size !== height);
      visibleBox = true;
      height = size;
      if (remote && restore) {
        scrollTop = scrollTop * next / rowHeight;
        rowHeight = next;
        if (!restoring) {
          box.scrollTop = scrollTop;
          scrollTop = box.scrollTop;
          recordPosition();
        }
      } else if (!scale && restore) {
        restoring = true;
        rowHeight = next;
        scrollTop = positionFor(allIds, priorIds, false);
        loaded = Math.min(Math.max(12, total), Math.max(loaded, Math.ceil((scrollTop + size) / rowHeight) + 1));
        fetchAtPosition(true);
      } else rowHeight = next;
    });
    observer.observe(box);
    return () => { observer.disconnect(); request++; };
  });
</script>
{#snippet sortable(key, label, column)}
  <th scope="col" class={column} aria-sort={sort === key ? (direction === 'desc' ? 'descending' : 'ascending') : undefined}>
    {#if scale}{label}
    {:else}
      <button class="column-sort" onclick={() => onFilters('sort', key)}>
        {label}{#if sort === key}<span class:descending={direction === 'desc'}><Icon name="arrow" size={14}/></span>{/if}
      </button>
    {/if}
  </th>
{/snippet}
<section class="library" aria-label={title}>
  <div class="library-heading"><div class="library-symbol"><Icon name={inbox ? 'inbox' : 'folder'} size={32}/></div><div><h1 tabindex="-1">{title}</h1><p>{total.toLocaleString()} {total === 1 ? 'track' : 'tracks'}</p></div>{#if onScan}<button class="collection-scan" disabled={scanning} onclick={onScan}>Scan folders</button>{/if}</div>
  {#if scale}
    <p class="message">Scale preview · 100,000 synthetic rows generated on demand. Read-only.</p>
  {:else}
    {#if inbox}
      <div class="filter-tabs" aria-label="Track status">
        {#each [['all','All'],...Object.entries(labels)] as [value,label]}
          <button class:active={filters.status===value} aria-pressed={filters.status===value} onclick={()=>onFilters('status',value)}>{label}</button>
        {/each}
      </div>
    {/if}
    <div class="filters">
      <div class="search-field"><Icon name="search" size={18}/><input id="library-search" name="query" aria-label="Search tracks" type="search" placeholder="Search title, artist, album or filename" maxlength="500" value={filters.query} oninput={e=>onFilters('query',e.currentTarget.value)}/></div>
      <select aria-label="Format" value={filters.format} onchange={e=>onFilters('format',e.currentTarget.value)}><option value="all">All formats</option>{#each audioFormats as f}<option>{f}</option>{/each}</select>
    </div>
  {/if}
  {#if total}<p class="table-scroll-hint small">Scroll sideways for more columns.</p>{/if}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (Scrollable region supports native keyboard scrolling.) -->
  <div class="track-scroll" role="region" bind:this={box} tabindex="0" onscroll={scrolled} onwheel={stopRestore} ontouchmove={stopRestore}
    onpointerdown={e=>{if(e.target===box)stopRestore();}}
    onkeydown={e=>{if(e.target===box && ['ArrowUp','ArrowDown','PageUp','PageDown','Home','End',' '].includes(e.key))stopRestore();}}
    data-cache-size={cache.length} aria-label="Track list">
    <table aria-rowcount={total+1}><caption class="sr-only">Music tracks.{#if !scale} Select rows or checkboxes for bulk actions.{/if}</caption>
      <thead><tr>
        <th scope="col" class="check-col">
          {#if !scale}
            <label class="check-target"><input type="checkbox" aria-label="Select all filtered results" checked={allSelected}
              indeterminate={selectedHere > 0 && !allSelected} disabled={!total || selectionLocked}
              onchange={event => selectResults(event.currentTarget.checked)}/></label>
            <span class="table-selection-count" aria-live="polite">
              {#if selectedCount}{selectedCount} selected{/if}
              {#if hidden}<span>{hidden} outside filter</span>{/if}
            </span>
          {:else}<span class="sr-only">Selection</span>{/if}
        </th>
        {@render sortable('title', 'Title', 'title-col')}
        {@render sortable('artist', 'Artist', 'artist-col')}
        {@render sortable('album', 'Album', 'album-col')}
        {#if !inbox}
          {@render sortable('year', 'Year', 'year-col')}
          {@render sortable('genre', 'Genre', 'genre-col')}
        {/if}
        {@render sortable('duration', 'Length', 'time-col')}
        {#if inbox}
          {@render sortable('status', 'Status', 'status-col')}
          {@render sortable('arrival', 'Added', 'date-col')}
        {:else}
          {@render sortable('finalized', 'Added to library', 'date-col')}
        {/if}
        {#if !scale}
          <th scope="col" class="actions-col">
            <button class="table-actions-trigger" popovertarget={'selected-actions-'+page} disabled={!selectedCount || busy || selectionLocked}>Actions</button>
            <div id={'selected-actions-'+page} class="table-actions-menu" popover>
              {#if inbox && onMove}<button popovertarget={'selected-actions-'+page} popovertargetaction="hide" onclick={onMove}>Review move</button>{/if}
              <button disabled={!onFindMatches} popovertarget={'selected-actions-'+page} popovertargetaction="hide" onclick={onFindMatches}>Find matches</button>
              <button popovertarget={'selected-actions-'+page} popovertargetaction="hide" onclick={onEditSelection}>Edit selected</button>
              <button popovertarget={'selected-actions-'+page} popovertargetaction="hide" onclick={() => onSelection([])}>Clear selection</button>
            </div>
          </th>
        {/if}
      </tr></thead>
      <tbody>
        {#if windowRange.paddingTop}<tr aria-hidden="true" class="spacer"><td style:height={windowRange.paddingTop+'px'}></td></tr>{/if}
        {#each visible as {track,index} (track?.id ?? index)}
          {#if track}
          {@const trackTitle = track.tags.title || track.path.split('/').at(-1)}
          {@const status = remote ? track.status : reviewById[track.id]?.status}
          {@const reason = remote ? track.statusReason : reviewById[track.id]?.reason}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions (The checkbox is the keyboard-accessible selection control.) -->
          <tr data-track-id={track.id} class:selectable={!scale && !selectionLocked} class:selected={selection.ids.includes(track.id)} aria-rowindex={index+2}
            onclick={event=>{if(!scale && !event.target.closest('button, label, input, dialog, [popover]')) toggle(track.id);}}>
            <td class="check-col"><label class="check-target"><input id={'track-select-'+track.id} type="checkbox" aria-label={'Select '+trackTitle} checked={selection.ids.includes(track.id)} onchange={()=>toggle(track.id)} disabled={scale || selectionLocked}/></label></td>
            <td><div class="track-info"><Artwork {track}/><div class="track-copy"><strong class="track-title" title={trackTitle}>{trackTitle}</strong><span>{track.format}</span></div></div></td>
            <td class="artist-col" title={track.tags.artist}>{track.tags.artist || '—'}</td>
            <td class="album-col" title={track.tags.album}>{track.tags.album || '—'}</td>
            {#if !inbox}<td class="year-col">{track.tags.year || '—'}</td><td class="genre-col" title={track.tags.genre}>{track.tags.genre || '—'}</td>{/if}
            <td class="time-col">{duration(track.duration)}</td>
            {#if inbox}<td class="status-col"><span class={'status '+status}>{labels[status]}</span>{#if reason}<span class="status-reason" title={reason}>{reason}</span>{/if}</td>{/if}
            <td class="date-col">{formattedDate(inbox ? track.arrivedAt : track.finalizedAt)}</td>
            {#if !scale}
              <td class="actions-col">
                <div class="row-actions">
                  <button id={'row-edit-'+track.id} aria-label={'Edit track '+trackTitle} title="Edit track" disabled={busy} onclick={event=>onEditTrack(track.id,event.currentTarget.id)}><Icon name="edit" size={16}/><span>Edit track</span></button>
                  <button id={'row-find-'+track.id} aria-label={'Find match for '+trackTitle} title="Find match" disabled={busy || !onFindTrack} onclick={event=>onFindTrack(track.id,event.currentTarget.id)}><Icon name="search" size={16}/><span>Find match</span></button>
                </div>
                <button class="row-actions-trigger" id={'row-actions-'+track.id} popovertarget={'row-menu-'+track.id} aria-label={'Actions for '+trackTitle} disabled={busy}><Icon name="more"/></button>
                <div class="row-actions-menu" id={'row-menu-'+track.id} popover>
                  <button disabled={busy} popovertarget={'row-menu-'+track.id} popovertargetaction="hide" onclick={()=>onEditTrack(track.id,'row-actions-'+track.id)}><Icon name="edit" size={16}/>Edit track</button>
                  <button disabled={busy || !onFindTrack} popovertarget={'row-menu-'+track.id} popovertargetaction="hide" onclick={()=>onFindTrack(track.id,'row-actions-'+track.id)}><Icon name="search" size={16}/>Find match</button>
                </div>
              </td>
            {/if}
          </tr>
          {:else}
            <tr aria-hidden="true" class="spacer"><td style:height={rowHeight+'px'}></td></tr>
          {/if}
        {/each}
        {#if windowRange.paddingBottom}<tr aria-hidden="true" class="spacer"><td style:height={windowRange.paddingBottom+'px'}></td></tr>{/if}
      </tbody>
    </table>
    {#if !total&&!loading&&!error}<div class="empty"><Icon name="search" size={26}/><h2>No tracks found</h2><p>Try a different search or clear your filters.</p><button onclick={()=>onFilters('reset','')}>Clear filters</button></div>{/if}
  </div>
  <div class="list-footer" aria-live="polite">{#if error}<p class="error">{error}</p><button onclick={()=>retry++}>Retry loading</button>{:else if loading}<span>Loading tracks…</span>{:else if !remote}<span>{scale ? total.toLocaleString()+' logical rows · bounded cache' : Math.min(loaded,total)+' of '+total+' tracks loaded'}</span>{#if loaded<total||scale}<button onclick={more}>Load more</button>{:else}<span>End of library</span>{/if}{/if}</div>
</section>

<style>
  .collection-scan { margin-inline-start: auto; }
  @media (max-width: 760px) {
    .library-heading { flex-wrap: wrap; }
    .collection-scan { margin-inline-start: 0; }
  }
</style>
