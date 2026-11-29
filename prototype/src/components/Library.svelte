<script>
  import { onMount, tick, untrack } from 'svelte';
  import { nearestTrackId } from '../lib/library.js';
  import { getWindow, planRowRange } from '../lib/window.js';
  import Artwork from './Artwork.svelte';
  import Icon from './Icon.svelte';
  import { loadColumnWidths, maximumColumnWidth, minimumColumnWidths, saveColumnWidths } from '../lib/column-widths.js';
  import { defaultColumnOrder, insertColumn, loadColumnOrder, moveColumn, saveColumnOrder } from '../lib/column-order.js';
  const columns = {
    title: ['Title', 'title-col'], artist: ['Artist', 'artist-col'], album: ['Album', 'album-col'],
    year: ['Year', 'year-col'], genre: ['Genre', 'genre-col'], format: ['Format', 'format-col'],
    duration: ['Length', 'time-col'], status: ['Status', 'status-col'],
    arrival: ['Added', 'date-col'], finalized: ['Added to library', 'date-col'],
  };
  let { readRange, page, filters, sort, direction, reviewById, selection, list, onFilters, onSelection, onList, onEditTrack, onFindTrack, onEditSelection, onFindMatches, allIds = [], scale = false, scenario = 'normal', refreshKey = 0, busy, onMove,
    remoteTotal = null, selectedOnly = false, onSelectedOnly, onToggle, onSelectAll, onScan, scanning = false, selectionLocked = false } = $props();
  let box = $state(), height = $state(470), rowHeight = $state(matchMedia('(max-width:760px)').matches ? 80 : 64);
  let table = $state();
  let widths = $state(untrack(() => scale ? {} : loadColumnWidths(page)));
  let order = $state(untrack(() => scale ? defaultColumnOrder.library : loadColumnOrder(page)));
  let orderMessage = $state('');
  let measuredWidths = $state({});
  let horizontalOverflow = $state(false);
  let resize;
  let draggedColumn = $state(null), dropTarget = $state(null);
  let drag, dragFrame;
  const minimum = $derived(minimumColumnWidths[page] || minimumColumnWidths.library);
  const resizedWidth = $derived(Object.keys(widths).length
    ? Object.entries(minimum).reduce((sum, [column, width]) => sum + (widths[column] ?? width), 0) : 0);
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
  let selectedHere = $derived(selectedOnly ? total : selectedCount - hidden);
  let allSelected = $derived(total > 0 && selectedHere === total);
  const dateFormatter = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' });
  const dateTimeFormatter = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
  function formattedDate(value) {
    return value ? (inbox ? dateFormatter : dateTimeFormatter).format(new Date(value)) : '—';
  }

  function commitOrder(next, column) {
    if (next === order) return false;
    order = next;
    saveColumnOrder(page, order);
    orderMessage = columns[column][0] + ' moved to position ' + (order.indexOf(column) + 1) + ' of ' + order.length + '.';
    return true;
  }

  async function reorderWithKeyboard(event, column) {
    if (!event.shiftKey || event.altKey || event.ctrlKey || event.metaKey || drag || resize) return;
    const delta = event.key === 'ArrowLeft' ? -1 : event.key === 'ArrowRight' ? 1 : 0;
    if (!delta) return;
    event.preventDefault();
    const headerButton = event.currentTarget;
    if (!commitOrder(moveColumn(order, column, delta), column)) return;
    await tick();
    headerButton.focus();
  }

  function updateColumnDrop() {
    const { x, y } = drag;
    const viewport = box.getBoundingClientRect();
    const header = table.tHead.getBoundingClientRect();
    const leading = Math.max(viewport.left + 1, table.tHead.querySelector('.check-col').getBoundingClientRect().right);
    const trailing = Math.min(viewport.left + box.clientWidth - 1, table.tHead.querySelector('.actions-col').getBoundingClientRect().left);
    const inside = x >= viewport.left && x <= viewport.right && y >= header.top && y <= header.bottom;
    let target;
    if (inside && trailing > leading) {
      const edge = Math.min(32, (trailing - leading) / 4);
      const delta = x <= leading + edge ? -10 : x >= trailing - edge ? 10 : 0;
      const scrollLeft = box.scrollLeft;
      if (delta) box.scrollLeft += delta;
      const cell = document.elementFromPoint(Math.max(leading + 1, Math.min(x, trailing - 1)), y)?.closest('th[data-column]');
      if (cell && table.contains(cell) && cell.dataset.column !== draggedColumn) {
        const bounds = cell.getBoundingClientRect();
        target = { column: cell.dataset.column, after: x >= bounds.left + bounds.width / 2 };
      }
      if (box.scrollLeft !== scrollLeft) dragFrame = requestAnimationFrame(updateColumnDrop);
    }
    dropTarget = target;
  }

  function startColumnDrag(event, column) {
    if (event.button !== 0 || drag || resize) return;
    const handle = event.currentTarget;
    handle.setPointerCapture(event.pointerId);
    event.preventDefault();
    drag = { handle, pointer: event.pointerId, x: event.clientX, y: event.clientY };
    draggedColumn = column;
  }

  function moveColumnDrag(event) {
    if (drag?.pointer !== event.pointerId) return;
    drag.x = event.clientX;
    drag.y = event.clientY;
    cancelAnimationFrame(dragFrame);
    updateColumnDrop();
  }

  function endColumnDrag(event, commit = false) {
    if (drag?.pointer !== event.pointerId) return;
    if (commit && dropTarget) {
      commitOrder(insertColumn(order, draggedColumn, dropTarget.column, dropTarget.after), draggedColumn);
    }
    const { handle, pointer } = drag;
    drag = null;
    draggedColumn = null;
    dropTarget = null;
    cancelAnimationFrame(dragFrame);
    if (handle.hasPointerCapture(pointer)) handle.releasePointerCapture(pointer);
  }

  function measureColumns() {
    return Object.fromEntries([...table.querySelectorAll('th[data-column]')].map(header => [
      header.dataset.column,
      Math.min(maximumColumnWidth, Math.max(minimum[header.dataset.column], Math.round(header.getBoundingClientRect().width))),
    ]));
  }

  function resizeColumn(column, width, layout) {
    widths = { ...layout, [column]: Math.round(Math.max(minimum[column], Math.min(maximumColumnWidth, width))) };
  }

  function startResize(event, column) {
    if (event.button !== 0 || resize || drag) return;
    const handle = event.currentTarget;
    const layout = { ...measureColumns(), ...widths };
    event.preventDefault();
    handle.focus({ preventScroll: true });
    handle.setPointerCapture(event.pointerId);
    resize = { column, pointer: event.pointerId, x: event.clientX, layout, original: widths };
  }

  function moveResize(event) {
    if (resize?.pointer !== event.pointerId) return;
    const { column, x, layout } = resize;
    const delta = event.clientX - x;
    if (delta || widths !== resize.original) resizeColumn(column, layout[column] + delta, layout);
  }

  function finishResize(event, commit) {
    if (resize?.pointer !== event.pointerId) return;
    if (commit && widths !== resize.original) saveColumnWidths(page, widths);
    else if (!commit) widths = resize.original;
    resize = null;
  }

  function resizeWithKeyboard(event, column) {
    const direction = event.key === 'ArrowLeft' ? -1 : event.key === 'ArrowRight' ? 1 : 0;
    if (!direction || resize) return;
    event.preventDefault();
    const layout = { ...measureColumns(), ...widths };
    resizeColumn(column, layout[column] + direction * (event.shiftKey ? 32 : 8), layout);
    saveColumnWidths(page, widths);
  }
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
    const filterKey = JSON.stringify([filters, sort, direction, selectedOnly]); refreshKey; scenario; retry;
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
      horizontalOverflow = box.scrollWidth > box.clientWidth;
      if (!scale && box.clientWidth) measuredWidths = measureColumns();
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
    observer.observe(table);
    return () => { observer.disconnect(); cancelAnimationFrame(dragFrame); request++; };
  });
</script>
{#snippet sortable(key, label, column)}
  <th scope="col" class={column} class:resizable={!scale} class:dragged-column={draggedColumn === key}
    class:drop-before={dropTarget?.column === key && !dropTarget.after} class:drop-after={dropTarget?.column === key && dropTarget.after}
    data-column={key} style:width={widths[key] ? widths[key] + 'px' : undefined} aria-sort={sort === key ? (direction === 'desc' ? 'descending' : 'ascending') : undefined}>
    {#if scale}{label}
    {:else}
      <div class="column-heading">
        <span class="column-grip" title={'Drag ' + label + ' to reorder'} aria-hidden="true"
          onpointerdown={event => startColumnDrag(event, key)} onpointermove={moveColumnDrag}
          onpointerup={event => endColumnDrag(event, true)} onpointercancel={endColumnDrag} onlostpointercapture={endColumnDrag}>
          <Icon name="grip" size={16}/>
        </span>
        <button class="column-sort" aria-label={label} aria-keyshortcuts="Shift+ArrowLeft Shift+ArrowRight"
          title="Shift + Left or Right to move column"
          onclick={() => onFilters('sort', key)} onkeydown={event => reorderWithKeyboard(event, key)}>
          <span class="column-label">{label}</span>
          {#if sort === key}<span class="sort-direction" class:descending={direction === 'desc'}><Icon name="arrow" size={14}/></span>{/if}
        </button>
      </div>
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (This separator is the keyboard-operable column boundary.) -->
      <div class="column-resize" role="separator" tabindex="0" aria-label={'Resize ' + label}
        aria-orientation="vertical" aria-valuemin={minimum[key]} aria-valuemax={maximumColumnWidth}
        aria-valuenow={widths[key] ?? Math.max(minimum[key], measuredWidths[key] ?? 0)}
        onpointerdown={event => startResize(event, key)} onpointermove={moveResize}
        onpointerup={event => finishResize(event, true)} onpointercancel={event => finishResize(event, false)}
        onlostpointercapture={event => finishResize(event, false)} onkeydown={event => resizeWithKeyboard(event, key)}></div>
    {/if}
  </th>
{/snippet}
<svelte:window onkeydown={event => {
  if (event.key === 'Escape' && drag) {
    event.preventDefault();
    endColumnDrag({ pointerId: drag.pointer });
  }
}}/>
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
    </div>
  {/if}
  {#if !scale}
    {@const disabled = !selectedCount || busy || selectionLocked}
    <div class="selection-toolbar" role="group" aria-label="Selection actions">
      <button disabled={disabled || !onFindMatches} onclick={onFindMatches}><Icon name="search" size={16}/>Find matches</button>
      <button disabled={disabled} onclick={onEditSelection}>Edit selected</button>
      {#if inbox && onMove}<button class="primary" disabled={disabled} onclick={onMove}>Review move</button>{/if}
      <button class="text-button" disabled={disabled} onclick={() => onSelection([])}>Clear selection</button>
      <button class="selected-only" aria-pressed={selectedOnly} disabled={!selectedCount && !selectedOnly}
        onclick={() => onSelectedOnly(!selectedOnly)}>Selected only</button>
      <span class="selection-summary" class:sr-only={!selectedCount} aria-live="polite">
        {#if selectedCount}{selectedCount.toLocaleString()} selected{#if hidden}{' · '}{hidden.toLocaleString()} outside current filter{/if}{/if}
      </span>
    </div>
    <span class="sr-only" role="status" aria-atomic="true">{orderMessage}</span>
  {/if}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (Scrollable region supports native keyboard scrolling.) -->
  <div class="track-scroll" class:music-library={!inbox} class:scale class:horizontal-overflow={horizontalOverflow} role="region" bind:this={box} tabindex="0" onscroll={scrolled} onwheel={stopRestore} ontouchmove={stopRestore}
    onpointerdown={e=>{if(e.target===box)stopRestore();}}
    onkeydown={e=>{if(e.target===box && ['ArrowUp','ArrowDown','PageUp','PageDown','Home','End',' '].includes(e.key))stopRestore();}}
    data-cache-size={cache.length} aria-label="Track list">
    <table bind:this={table} class:resized={resizedWidth > 0} style:--resized-data-width={resizedWidth + 'px'} aria-rowcount={total+1}><caption class="sr-only">Music tracks.{#if !scale} Select rows or checkboxes for bulk actions.{/if}</caption>
      <thead><tr>
        <th scope="col" class="check-col">
          {#if !scale}
            <label class="check-target"><input type="checkbox" aria-label="Select all filtered results" checked={allSelected}
              indeterminate={selectedHere > 0 && !allSelected} disabled={!total || selectionLocked}
              onchange={event => selectResults(event.currentTarget.checked)}/></label>
          {:else}<span class="sr-only">Selection</span>{/if}
        </th>
        {#each order as column (column)}
          {@render sortable(column, columns[column][0], columns[column][1])}
        {/each}
        {#if !scale}
          <th scope="col" class="actions-col"><span class="sr-only">Track actions</span></th>
        {/if}
      </tr></thead>
      <tbody>
        {#if windowRange.paddingTop}<tr aria-hidden="true" class="spacer"><td style:height={windowRange.paddingTop+'px'}></td></tr>{/if}
        {#each visible as {track,index} (track?.id ?? index)}
          {#if track}
          {@const trackTitle = track.tags.title || track.path.split('/').at(-1)}
          {@const added = formattedDate(inbox ? track.arrivedAt : track.finalizedAt)}
          {@const status = remote ? track.status : reviewById[track.id]?.status}
          {@const reason = remote ? track.statusReason : reviewById[track.id]?.reason}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions (The checkbox is the keyboard-accessible selection control.) -->
          <tr data-track-id={track.id} class:selectable={!scale && !selectionLocked} class:selected={selection.ids.includes(track.id)} aria-rowindex={index+2}
            onclick={event=>{if(!scale && !event.target.closest('button, label, input, dialog, [popover]')) toggle(track.id);}}>
            <td class="check-col"><label class="check-target"><input id={'track-select-'+track.id} type="checkbox" aria-label={'Select '+trackTitle} checked={selection.ids.includes(track.id)} onchange={()=>toggle(track.id)} disabled={scale || selectionLocked}/></label></td>
            {#each order as column (column)}
              {#if column === 'title'}
                <td><div class="track-info"><Artwork {track}/><div class="track-copy"><strong class="track-title" title={trackTitle}>{trackTitle}</strong>
                  {#if inbox && status}<span class={'inline-track-status status '+status} title={reason}>{status === 'blocked' && reason ? reason : labels[status]}</span>{/if}
                </div></div></td>
              {:else if column === 'format'}
                <td class="format-col">{track.format || '—'}</td>
              {:else if column === 'duration'}
                <td class="time-col">{duration(track.duration)}</td>
              {:else if column === 'status'}
                <td class="status-col"><span class={'status '+status}>{labels[status]}</span>{#if reason}<span class="status-reason" title={reason}>{reason}</span>{/if}</td>
              {:else if column === 'arrival' || column === 'finalized'}
                <td class="date-col" title={added}>{added}</td>
              {:else}
                <td class={columns[column][1]} title={track.tags[column]}>{track.tags[column] || '—'}</td>
              {/if}
            {/each}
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
    {#if !total && !loading && !error}
      <div class="empty"><Icon name="search" size={26}/>
        {#if selectedOnly}
          <h2>No selected tracks match</h2><button onclick={() => onSelectedOnly(false)}>Show matching tracks</button>
        {:else}
          <h2>No tracks found</h2><p>Try a different search or clear your filters.</p><button onclick={()=>onFilters('reset','')}>Clear filters</button>
        {/if}
      </div>
    {/if}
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
