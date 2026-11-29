<script>
  import { onMount } from 'svelte';
  import Icon from './Icon.svelte';
  import Artwork from './Artwork.svelte';
  import { effectiveTrack,bulkValues,groupSelection,matchNeedsReview } from '../lib/editing.js';
  let { tracks, drafts, editor, search, scenario, inbox = false, review, tab = $bindable('edit'), bulk = $bindable(false), onChange, onPick, pickingMatch = false, onSearch, onCancelSearch, onActive, onMode, onClose, onPreview, onNext, albumGroup, folderGroup = [], onGroup, duplicates, onOpenFile, onCover, onRetryCover, onKeepOriginalCover, coverPreparing = false, production = false, remoteNavigation = null, scopeCount = null, scopeValues = null, lookup = null, onRetry } = $props();
  let query=$state('');
  let sourceUrl=$state('');
  let selected=$derived(editor.ids.map(id=>tracks.find(t=>t.id===id)).filter(Boolean));
  let track=$derived(tracks.find(t=>t.id===editor.activeId)||selected[0]);
  let position=$derived(remoteNavigation?.index ?? selected.indexOf(track));
  let total=$derived(scopeCount ?? selected.length);
  let draft=$derived(drafts[track.id]);
  let effective=$derived(effectiveTrack(track,draft));
  let values=$derived(bulk && scopeValues ? scopeValues : bulkValues(bulk?selected.map(t=>effectiveTrack(t,drafts[t.id])):[effective]));
  let candidates=$derived(search?.candidatesById?.[track.id]||[]);
  let sourceFilter = $state({ trackId: '', sources: [] });
  let matchSources = $derived([...new Set(candidates.map(candidate => candidate.provider))]);
  let activeSources = $derived(sourceFilter.trackId === track.id
    ? sourceFilter.sources.filter(source => matchSources.includes(source)) : []);
  let visibleCandidates = $derived(activeSources.length
    ? candidates.filter(candidate => activeSources.includes(candidate.provider)) : candidates);
  let searchTotal=$derived(search?.total ?? search?.ids?.length ?? 0);
  let sourceFailures=$derived(Object.entries(search?.sources || {}).filter(([, status]) =>
    status !== 'available' && (lookup?.sourceUrl || status !== 'not configured')));
  let searching=$derived(['running', 'queued'].includes(search?.status));
  let groups=$derived(groupSelection(selected,editor.mode));
  const mainFields=[['title','Title'],['artist','Artist'],['album','Album'],['year','Year'],['genre','Genre']];
  const advanced=[['albumartist','Album artist'],['date','Release date'],['track','Track number'],['tracktotal','Total tracks'],['disc','Disc number'],['disctotal','Total discs'],['composer','Composer'],['comment','Comment']];
  function duration(seconds) { if (!seconds) return '—'; return Math.floor(seconds / 60) + ':' + String(seconds % 60).padStart(2, '0'); }
  function filterSource(source) {
    const sources = !source ? [] : activeSources.includes(source)
      ? activeSources.filter(active => active !== source) : [...activeSources, source];
    sourceFilter = { trackId: track.id, sources };
  }
  function change(field,value,clear=false){onChange({ids:bulk?editor.ids:[track.id],field,value,clear});}
  function find(){
    tab='matches';
    onSearch?.(bulk?editor.ids:[track.id],query);
  }
  function labelValue(field){return values[field]?.mixed?'':(values[field]?.value??'');}
  function selectTrack(id){
    if (!id) return;
    bulk = false;
    onActive(id);
  }
  let uploadError=$state('');
  let coverSaving=$state(false);
  const coverTypes = ['image/png', 'image/jpeg', 'image/webp'];
  const coverIds = () => bulk ? editor.ids : [track.id];

  async function saveImage(load, apply = onCover) {
    if (!apply || coverSaving) return;
    uploadError = '';
    coverSaving = true;
    const ids = coverIds();
    try {
      const file = await load();
      if (file !== undefined) await apply(file, ids);
    } catch (error) { uploadError = error.message; }
    finally { coverSaving = false; }
  }

  function pasteCover(event) {
    const file = Array.from(event.clipboardData?.files || []).find(item => coverTypes.includes(item.type));
    if (!file || !onCover) return;
    event.preventDefault();
    void saveImage(() => file);
  }

  function readClipboard() {
    void saveImage(async () => {
      try {
        for (const item of await navigator.clipboard.read()) {
          const type = coverTypes.find(format => item.types.includes(format));
          if (type) return new File([await item.getType(type)], 'cover.' + type.split('/')[1], { type });
        }
      } catch {
        throw new Error('Press Ctrl+V or Command+V here, or upload an image.');
      }
      throw new Error('Copy a PNG, JPEG or WebP image first.');
    });
  }
  let panel;

  onMount(() => {
    function fitPanel() {
      const top = Math.max(20, panel.getBoundingClientRect().top);
      panel.style.setProperty('--editor-top', top + 'px');
    }
    const observer = new ResizeObserver(fitPanel);
    observer.observe(panel.closest('main'));
    window.addEventListener('scroll', fitPanel, { passive: true });
    window.addEventListener('resize', fitPanel);
    fitPanel();
    return () => {
      observer.disconnect();
      window.removeEventListener('scroll', fitPanel);
      window.removeEventListener('resize', fitPanel);
    };
  });
</script>
<aside class="editor-panel" aria-label="Metadata editor" bind:this={panel}>
  <div class="editor-body">
  <div class="panel-heading"><h2 id="editor-heading" tabindex="-1">{bulk?'Edit '+total+' tracks':'Edit metadata'}</h2><button class="icon-button" aria-label="Close editor" onclick={onClose}><Icon name="close"/></button></div>
  <div class="editor-track"><Artwork {track} label="Cover in file" large showLoadError/><div><h3>{track.tags.title||track.path.split('/').at(-1)}</h3><p>{track.tags.artist||'Unknown artist'} · {track.format}{production ? ' · ' + duration(track.duration) : ''}</p>{#if production}<p>{track.tags.album || 'No album'}</p>{/if}</div></div>
  {#if total>1 && !production}<div class="editor-scope">{#if !production}<label><input type="checkbox" bind:checked={bulk}/> Edit all {total} selected tracks</label><label for="active-track">Review one track</label><select id="active-track" value={track.id} onchange={e=>selectTrack(e.currentTarget.value)}>{#each selected as t}<option value={t.id}>{t.tags.title||t.path.split('/').at(-1)}</option>{/each}</select><label for="group-mode">Match grouping</label><select id="group-mode" value={editor.mode} onchange={e=>onMode(e.currentTarget.value)}><option value="single">Individual tracks</option><option value="album">Albums</option></select>{/if}
  {#if editor.mode==='album'}{#each groups as group}<p class="small">{group.id} · {group.trackIds.length} files{#if group.missingPositions.length} · Missing positions: {group.missingPositions.join(', ')}{/if}</p><details><summary>Review album mapping</summary><ul class="file-results">{#each selected.filter(t=>group.trackIds.includes(t.id)) as member}<li><span>{member.tags.title||'Untitled'}</span><span>{drafts[member.id]?.candidate?.tags.title||'Unmatched'}</span></li>{/each}</ul></details>{/each}{/if}</div>{/if}
  {#if inbox}
    {#each (production ? [['album', 'Album tracks', albumGroup]] : [['album', 'Review album', albumGroup], ['folder', 'Review source folder', folderGroup]]) as [kind, label, members]}
      {#if members.length > 1}
        <details class="review-group">
          <summary>{label} · {members.length} tracks</summary>
          <ul class="file-results">{#each members as member (member.id)}
            <li><span>{member.tags.title || member.path.split('/').at(-1)}</span></li>
          {/each}</ul>
          <button disabled={searching} onclick={()=>onGroup(kind)}>{production ? 'Edit album tags' : 'Edit group tags'}</button>
        </details>
      {/if}
    {/each}
  {/if}
  {#if duplicates.length}
    <details class="review-group">
      <summary>Possible duplicates · {duplicates.length}</summary>
      <p class="small path">{track.format} · {duration(track.duration)} · {track.path}</p>
      <ul class="file-results">{#each duplicates as match (match.id)}
        <li><button class="text-button" onclick={()=>onOpenFile(match.id)}>{match.tags.title}</button>
          <p class="small path">{match.format} · {duration(match.duration)} · {match.path}</p></li>
      {/each}</ul>
    </details>
  {/if}
  <div class="editor-tabs" aria-label="Editor section"><button class:active={tab==='matches'} aria-pressed={tab==='matches'} onclick={()=>tab='matches'}>Matches</button><button class:active={tab==='edit'} aria-pressed={tab==='edit'} disabled={pickingMatch} onclick={()=>tab='edit'}>Edit tags</button></div>
  {#if searching}<div class="search-progress" role="status"><p>Finding matches · {search.cursor} of {searchTotal}</p><progress max={Math.max(1, searchTotal)} value={search.cursor}></progress>{#if onCancelSearch}<button class="text-button" onclick={onCancelSearch}>Cancel search</button>{/if}</div>{/if}
  {#if search?.status==='paused'}<p class="message">Search paused after reload. Resume it from History.</p>{/if}
  {#if tab==='matches'}
    {#if !production}<p class="small">Simulated suggestions.</p>{/if}
    <form class="candidate-search" onsubmit={e=>{e.preventDefault();find();}}><label for="candidate-query">Search another match</label><input id="candidate-query" bind:value={query} placeholder="Title or artist" maxlength="500"/><div class="button-row"><button class="primary" disabled={searching || !onSearch}>Find matches</button><button type="button" disabled={searching || !onSearch} onclick={()=>{tab='matches';onSearch(bulk?editor.ids:[track.id],'',true);}}>{production ? 'Identify by fingerprint' : 'Fingerprint demo'}</button></div></form>
    {#if production}
      <form class="candidate-search source-lookup" onsubmit={event=>{
        event.preventDefault();
        const link = sourceUrl.trim();
        onSearch([track.id], '', false, false, 'single', link);
      }}>
        <label for="source-link">Paste track or release link</label>
        <input id="source-link" type="url" autocomplete="off" maxlength="2048" bind:value={sourceUrl} placeholder="https://…" required/>
        <button disabled={searching || !sourceUrl.trim()}>Look up link</button>
      </form>
    {/if}
    {#if scenario==='provider unavailable'}<p class="message">Spotify is unavailable in this scenario. Other enabled sources are used.</p>{/if}
    {#if production && !searching && (lookup?.error || sourceFailures.length)}
      <div class="message" role="status">
        {lookup?.error || sourceFailures.map(([name, status]) => name + ': ' + status).join(' · ')}
        {#if lookup && (lookup.error || sourceFailures.some(([, status]) => ['unavailable', 'timed out', 'rate limited'].includes(status)))}
          <button class="text-button" onclick={onRetry}>Try again</button>
        {/if}
      </div>
    {/if}
    {#if !searching&&!lookup?.error&&search?.candidatesById?.[track.id]&&candidates.length===0}<div class="empty compact"><h3>No matches found</h3><p>You can try another search or edit tags manually.</p><button onclick={()=>tab='edit'}>Edit manually</button></div>{/if}
    {#if matchSources.length > 1}
      <div class="match-sources" role="group" aria-label="Match sources">
        <button type="button" aria-pressed={!activeSources.length} onclick={() => filterSource()}>All sources</button>
        {#each matchSources as source (source)}
          <button type="button" aria-pressed={activeSources.includes(source)} onclick={() => filterSource(source)}>
            <Icon name={source} size={16}/>{source}
          </button>
        {/each}
      </div>
      <p class="small match-count" role="status">{visibleCandidates.length} {visibleCandidates.length === 1 ? 'match' : 'matches'}</p>
    {/if}
    <div class="candidates">{#each visibleCandidates as candidate}
      {@const selectedMatch = draft?.candidate?.id === candidate.id}
      <article class="candidate" class:chosen={selectedMatch}>
        <div class="match-details">
          {#if production && candidate.cover}<Artwork {track} cover={candidate.cover} label={candidate.provider + ' cover'}/>{/if}
          <div class="candidate-top"><strong>{candidate.tags.title}</strong><span>{[candidate.tags.artist, candidate.tags.album].filter(Boolean).join(' · ')}</span></div>
        </div>
        <span class="small source-label"><Icon name={candidate.provider} size={16}/>{candidate.provider} · {candidate.version} · {duration(candidate.duration)} · {candidate.score}/100</span>
        {#if candidate.position}<span class="small">{#if candidate.disc}Disc {candidate.disc} · {/if}Track {candidate.position}</span>{/if}
        {#if matchNeedsReview(track,candidate)}<span class="warning">Different duration · review this version</span>{/if}
        <div class="match-actions">
          <button class="text-button candidate-state" disabled={pickingMatch || coverSaving} onclick={()=>onPick(track.id,candidate)}>{selectedMatch ? 'Reapply match' : 'Use this match'}</button>
          {#if production && candidate.sourceUrl}<a class="small" href={candidate.sourceUrl} target="_blank" rel="noreferrer">Open on {candidate.provider}</a>{/if}
        </div>
      </article>
    {/each}</div>
  {:else}
    {#if draft?.candidate}<div class="selected-match"><strong class="source-label"><Icon name={draft.candidate.provider} size={16}/>{draft.candidate.provider} · Similarity {draft.candidate.score}/100</strong><span>{draft.candidate.version}</span><button class="text-button" onclick={()=>tab='matches'}>Change match</button></div>{:else}<div class="manual-note">Manual editing · no match needed <button class="text-button" disabled={!onSearch} onclick={find}>Find matches</button></div>{/if}
    {#if bulk}<p class="small">Mixed fields stay unchanged until you edit them. A match belongs only to its own track.</p>{/if}
    <div class="metadata-fields">{#each mainFields as [field,label]}
      <div class="field"><div class="field-label"><label for={'tag-'+field}>{label}{#if values[field]?.mixed}<span class="mixed">Mixed</span>{/if}</label><button class="text-button" aria-label={'Clear '+label} onclick={()=>change(field,undefined,true)}>Clear</button></div><input id={'tag-'+field} value={labelValue(field)} placeholder={values[field]?.mixed?'Mixed values · leave unchanged':''} oninput={e=>change(field,e.currentTarget.value)} maxlength="1000"/>{#if draft?.overrides?.[field]!==undefined&&!bulk}<span class="small">Manual override</span>{/if}</div>
    {/each}</div>
    <details class="advanced-fields"><summary>More metadata & file details</summary>
      {#each advanced as [field,label]}<div class="field"><div class="field-label"><label for={'tag-'+field}>{label}{#if values[field]?.mixed}<span class="mixed">Mixed</span>{/if}</label><button class="text-button" aria-label={'Clear '+label} onclick={()=>change(field,undefined,true)}>Clear</button></div><input id={'tag-'+field} value={labelValue(field)} placeholder={values[field]?.mixed?'Mixed values · leave unchanged':''} oninput={e=>change(field,e.currentTarget.value)} maxlength="2000"/></div>{/each}
      <label class="checkbox-line"><input type="checkbox" checked={!!labelValue('compilation')} onchange={e=>change('compilation',e.currentTarget.checked)}/>Compilation{#if values.compilation?.mixed}<span class="mixed">Mixed</span>{/if}</label><p class="small path">{track.path}</p><p class="small">Source IDs: {JSON.stringify(effective.tags.sourceIds||{})}</p>
    </details>
    <section class="cover-editor" aria-labelledby="cover-heading" onpaste={pasteCover}>
      <h3 id="cover-heading">Embedded cover</h3>
      <div class="cover-pair">
        <div>
          <Artwork {track} label="Cover in file" large showLoadError/><span class="small">In file</span>
          {#if track.cover && onKeepOriginalCover}
            <button class="text-button" disabled={coverSaving || pickingMatch} onclick={() => saveImage(() => null, onKeepOriginalCover)}>Use current cover</button>
          {/if}
        </div>
        <div>
          {#if production && draft?.catalogCover && !draft.catalogCover.id}
            <span class="small">Proposed</span>
            <span role="status">{coverPreparing ? 'Downloading cover…' : draft.catalogCover.error ? 'Cover unavailable' : 'Cover download pending'}</span>
            {#if !coverPreparing}<button class="text-button" onclick={onRetryCover}>Retry</button>{/if}
          {:else}
            <Artwork {track} cover={effective.cover} label="Proposed cover" large showLoadError/><span class="small">Proposed</span>
          {/if}
        </div>
      </div>
      <label for="cover-upload">Upload image</label>
      <input id="cover-upload" type="file" disabled={!onCover || coverSaving} accept={coverTypes.join(',')} onchange={event => {
        const file = event.currentTarget.files?.[0];
        event.currentTarget.value = '';
        if (file) void saveImage(() => file);
      }}/>
      <div class="cover-actions">
        <button class="text-button" disabled={!onCover || coverSaving} onclick={readClipboard}>Paste image</button>
      </div>
      {#if coverSaving}<p class="small" role="status">Saving cover…</p>{/if}
      {#if uploadError}<p class="error" role="alert">{uploadError}</p>{/if}
    </section>
  {/if}
  {#if inbox && review?.reason}<p class="message warning">{review.reason}</p>{/if}
  {#if inbox && matchNeedsReview(track, draft?.candidate) && draft?.approvedRevision !== track.revision}
    <p class="message warning">The proposed version has a different duration. Compare it before approving.</p>
  {/if}
  </div>
  <div class="editor-footer">
    {#if total > 1}
      <div class="editor-pagination" role="group" aria-label="Browse selected tracks">
        <button class="icon-button" aria-label="Previous track" title="Previous track" aria-disabled={position===0} onclick={()=>remoteNavigation ? remoteNavigation.step(-1) : selectTrack(selected[position-1]?.id)}><Icon name="left" size={16}/></button>
        <span aria-live="polite"><span class="sr-only">{track.tags.title || track.path.split('/').at(-1)}, track </span>{position+1} of {total}</span>
        <button class="icon-button" aria-label="Next track" title="Next track" aria-disabled={position===total-1} onclick={()=>remoteNavigation ? remoteNavigation.step(1) : selectTrack(selected[position+1]?.id)}><Icon name="right" size={16}/></button>
      </div>
    {/if}
    {#if inbox}
      {#if !bulk && (!production || total > 1)}
        <button disabled={searching} onclick={onNext}>{production ? 'Next to review' : 'Save & next'}</button>
      {/if}
      <button class="primary" onclick={()=>onPreview?.(bulk?editor.ids:[track.id])} disabled={searching || !onPreview}>{production && total > 1 ? 'Review '+total+' selected tracks' : 'Review move'} <Icon name="arrow" size={16}/></button>
    {:else}
      <button class="primary" onclick={()=>onPreview?.(bulk?editor.ids:[track.id])} disabled={searching || !onPreview}>Preview changes <Icon name="arrow" size={16}/></button>
    {/if}
  </div>
</aside>

<style>
  .candidate {
    background: var(--surface);
    border: var(--stroke);
    border-radius: var(--control-radius, 12px);
  }
  .match-details, .match-actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .candidate-top { min-width: 0; overflow-wrap: anywhere; }
  .match-actions { flex-wrap: wrap; }
  .match-actions a { padding-block: 12px; }
  .match-actions button { margin: 0; }
  .source-lookup { margin-block: 16px; }
  .source-lookup button { justify-self: start; }
  .match-sources { display: flex; flex-wrap: wrap; gap: 6px; }
  .match-sources button { gap: 5px; padding-inline: 10px; border-radius: 100px; font-size: 13px; }
  .match-sources button[aria-pressed="true"] { background: var(--accent); color: var(--accent-text); border-color: var(--link); }
  .match-count { margin-block: 8px 0; }
  .match-count + .candidates { margin-top: 8px; }
</style>
