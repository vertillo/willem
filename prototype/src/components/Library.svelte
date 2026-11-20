<script>
  import { onMount, tick, untrack } from 'svelte';
  import { audioFormats, nearestTrackId } from '../lib/library.js';
  import { getWindow, planRowRange } from '../lib/window.js';
  import Artwork from './Artwork.svelte';
  import Icon from './Icon.svelte';
  let { readRange, page, filters, sort, filterOptions, reviewById, selection, list, onFilters, onSelection, onList, onEditTrack, onFindTrack, onEditSelection, onFindMatches, allIds = [], scale = false, scenario = 'normal', refreshKey = 0, busy, onMove,
    savedViews, onSaveView, onRestoreView, onChangeView, remoteTotal = null, onToggle, onSelectAll, onScan, scanning = false, selectionLocked = false } = $props();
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
  let viewName = $state('');
  let facets = $derived(filterOptions || {});
  const providers = ['MusicBrainz', 'Spotify', 'Deezer', 'Discogs'];
  const extraLabels = { folder: 'Source folder', album: 'Album', year: 'Year', genre: 'Genre', provider: 'Match source' };
  let count = $derived(remote || scale ? total : Math.min(total, loaded));
  let windowRange = $derived(getWindow({ scrollTop, viewportHeight: height, rowHeight, count }));
  let visible = $derived(remote
    ? Array.from({ length: windowRange.end - windowRange.start }, (_, position) => {
      const index = windowRange.start + position;
      return { track: cache[index - cacheOffset], index };
    })
    : cache.map((track, i) => ({ track, index: cacheOffset + i })).filter(row => row.index >= windowRange.start && row.index < windowRange.end));
  let hidden = $derived(remote ? selection.outsideFilter : selection.ids.filter(id=>!allIds.includes(id)).length);
  const labels = $derived({ review:'Needs review', ready:remote?'Approved · not moved':'Ready to move', blocked:'Blocked' });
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
    const filterKey = JSON.stringify([filters, sort]); refreshKey; scenario; retry;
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
{#snippet facet(key, values)}
  <label class="facet"><span>{extraLabels[key]}</span>
    {#if remote && key !== 'provider'}
      <input value={filters[key]} list={'filter-' + key} onchange={e=>onFilters(key,e.currentTarget.value)} />
      <datalist id={'filter-' + key}>{#each values as value}<option {value}></option>{/each}</datalist>
    {:else}
    <select value={filters[key]} onchange={e=>onFilters(key,e.currentTarget.value)}>
      <option value="">Any</option>
      {#each values as value}<option {value}>{value}</option>{/each}
    </select>
    {/if}
  </label>
{/snippet}
<section class="library" aria-label={title}>
  <div class="library-heading"><div class="library-symbol"><Icon name={inbox ? 'inbox' : 'folder'} size={32}/></div><div><h1 tabindex="-1">{title}</h1><p>{total.toLocaleString()} tracks</p></div>{#if onScan}<button class="collection-scan" disabled={scanning} onclick={onScan}>Scan folders</button>{/if}</div>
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
      <select aria-label="Sort" value={sort} onchange={e=>onFilters('sort',e.currentTarget.value)}>
        {#each inbox ? [['arrival','Newest arrivals'],['review','Review first']] : [['title','Title'],['artist','Artist'],['year','Year'],['finalized','Recently finalized']] as [value,label]}
          <option {value}>Sort: {label}</option>
        {/each}
      </select>
    </div>
    <details class="filter-details">
      <summary>More filters</summary>
      <div class="filter-grid">
        {#if inbox}
          {@render facet('folder', facets.folder || [])}
          {@render facet('provider', providers)}
          <label class="facet">Min. similarity<input type="number" min="0" max="100" step="1" value={filters.minScore} oninput={e=>{if(e.currentTarget.validity.valid)onFilters('minScore',e.currentTarget.value);}}/></label>
          <label class="facet">Max. similarity<input type="number" min="0" max="100" step="1" value={filters.maxScore} oninput={e=>{if(e.currentTarget.validity.valid)onFilters('maxScore',e.currentTarget.value);}}/></label>
          <label class="checkbox-line"><input type="checkbox" checked={filters.missingTags} onchange={e=>onFilters('missingTags',e.currentTarget.checked)}/>Missing tags</label>
          <label class="checkbox-line"><input type="checkbox" checked={filters.moveIssues} onchange={e=>onFilters('moveIssues',e.currentTarget.checked)}/>Move issues</label>
        {:else}
          {#each ['album','year','genre'] as key}{@render facet(key, facets[key] || [])}{/each}
          <label class="facet">Finalized from<input type="date" value={filters.finalizedFrom} onchange={e=>onFilters('finalizedFrom',e.currentTarget.value)}/></label>
          <label class="facet">Finalized to<input type="date" value={filters.finalizedTo} onchange={e=>onFilters('finalizedTo',e.currentTarget.value)}/></label>
        {/if}
        <label class="checkbox-line"><input type="checkbox" checked={filters.missingCover} onchange={e=>onFilters('missingCover',e.currentTarget.checked)}/>Missing cover</label>
        <button onclick={()=>onFilters('reset','')}>Clear filters</button>
      </div>
    </details>
    <details class="saved-views filter-details">
      <summary>Saved views{savedViews.length ? ` (${savedViews.length})` : ''}</summary>
      <form class="saved-view-row" onsubmit={event=>{event.preventDefault();if(onSaveView(viewName))viewName='';}}>
        <label class="facet">View name<input maxlength="80" required bind:value={viewName} placeholder="Name these filters"/></label>
        <button disabled={!viewName.trim() || savedViews.length >= 64}>Save view</button>
      </form>
      {#each savedViews as view (view.id)}
        <form class="saved-view-row" onsubmit={event=>{event.preventDefault();onChangeView(view.id,new FormData(event.currentTarget).get('name'));}}>
          <label class="facet">Name<input name="name" required maxlength="80" value={view.name}/></label>
          <button type="button" onclick={()=>onRestoreView(view)}>Open view</button>
          <button>Rename</button>
          <button type="button" onclick={()=>onChangeView(view.id)}>Delete view</button>
        </form>
      {/each}
    </details>
    <div class="selection-bar"><div aria-live="polite"><strong>{selectedCount ? selectedCount+' selected' : 'Select tracks to get started'}</strong>{#if hidden}<span class="muted"> · {hidden} outside this filter</span>{/if}</div>
      <div class="selection-options"><button class="text-button" disabled={!total || selectionLocked} onclick={()=>remote?onSelectAll():onSelection([...allIds])}>Select all {total} results</button>{#if selectedCount}<button class="text-button" disabled={selectionLocked} onclick={()=>onSelection([])}>Clear</button>{/if}</div>
    </div>
    <div class="bulk-actions">
      {#if inbox}
        <button class="primary inbox-workflow-action" disabled={busy || !selectedCount || !onMove} onclick={onMove}>Review move <Icon name="arrow" size={16}/></button>
      {/if}
      {#if selectedCount}
        <button disabled={busy || !onFindMatches} onclick={onFindMatches}><Icon name="search" size={16}/>Find matches</button><button disabled={busy} onclick={onEditSelection}>{remote && selectedCount > 1 ? 'Edit tags for '+selectedCount+' tracks' : 'Edit selected ('+selectedCount+')'}</button>
      {/if}
    </div>
  {/if}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (Scrollable region supports native keyboard scrolling.) -->
  <div class="track-scroll" role="region" bind:this={box} tabindex="0" onscroll={scrolled} onwheel={stopRestore} ontouchmove={stopRestore}
    onpointerdown={e=>{if(e.target===box)stopRestore();}}
    onkeydown={e=>{if(e.target===box && ['ArrowUp','ArrowDown','PageUp','PageDown','Home','End',' '].includes(e.key))stopRestore();}}
    data-cache-size={cache.length} aria-label="Track list">
    <table aria-rowcount={total+1}><caption class="sr-only">Music tracks.{#if !scale} Select rows or checkboxes for bulk actions.{/if}</caption>
      <thead><tr><th class="check-col"><span class="sr-only">Select</span></th><th class="title-col">Title</th><th class="album-col">Album</th><th class="time-col">Time</th>{#if inbox}<th class="status-col">Status</th>{/if}{#if !scale}<th class="actions-col"><span class="sr-only">Actions</span></th>{/if}</tr></thead>
      <tbody>
        {#if windowRange.paddingTop}<tr aria-hidden="true" class="spacer"><td style:height={windowRange.paddingTop+'px'}></td></tr>{/if}
        {#each visible as {track,index} (track?.id ?? index)}
          {#if track}
          {@const trackTitle = track.tags.title || track.path.split('/').at(-1)}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions (The checkbox is the keyboard-accessible selection control.) -->
          <tr data-track-id={track.id} class:selectable={!scale && !selectionLocked} class:selected={selection.ids.includes(track.id)} aria-rowindex={index+2}
            onclick={event=>{if(!scale && !event.target.closest('button, label, input, dialog, [popover]')) toggle(track.id);}}>
            <td class="check-col"><label class="check-target"><input id={'track-select-'+track.id} type="checkbox" aria-label={'Select '+trackTitle} checked={selection.ids.includes(track.id)} onchange={()=>toggle(track.id)} disabled={scale || selectionLocked}/></label></td>
            <td><div class="track-info"><Artwork {track}/><div class="track-copy"><strong class="track-title" title={trackTitle}>{trackTitle}</strong><span>{track.tags.artist||'Unknown artist'}<span class="phone-meta"> · {track.format}</span></span>{#if inbox}<span class="inline-track-status">{labels[(remote?track.status:reviewById[track.id]?.status)]}</span>{/if}</div></div></td>
            <td class="album-col"><span title={track.tags.album}>{track.tags.album||'No album'}</span></td><td class="time-col">{duration(track.duration)}</td>{#if inbox}<td class="status-col"><span class={'status '+(remote?track.status:reviewById[track.id]?.status)}>{labels[(remote?track.status:reviewById[track.id]?.status)]}</span>{#if (remote?track.probeError:reviewById[track.id]?.reason)}<span class="status-reason" title={remote?track.probeError:reviewById[track.id].reason}>{remote?track.probeError:reviewById[track.id].reason}</span>{/if}</td>{/if}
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
  <div class="list-footer" aria-live="polite">{#if error}<p class="error">{error}</p><button onclick={()=>retry++}>Retry loading</button>{:else if loading}<span>Loading tracks…</span>{:else}<span>{remote ? total.toLocaleString()+' tracks' : scale ? total.toLocaleString()+' logical rows · bounded cache' : Math.min(loaded,total)+' of '+total+' tracks loaded'}</span>{#if !remote&&(loaded<total||scale)}<button onclick={more}>Load more</button>{:else if !remote}<span>End of library</span>{/if}{/if}</div>
</section>

<style>
  .collection-scan { margin-inline-start: auto; }
  @media (max-width: 760px) {
    .library-heading { flex-wrap: wrap; }
    .collection-scan { margin-inline-start: 0; }
  }
</style>
