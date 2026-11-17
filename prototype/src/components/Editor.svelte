<script>
  import { untrack } from 'svelte';
  import Icon from './Icon.svelte';
  import Artwork from './Artwork.svelte';
  import { effectiveTrack,bulkValues,groupSelection,matchNeedsReview } from '../lib/editing.js';
  let { tracks, drafts, editor, search, scenario, inbox = false, review, onApprove, onChange, onPick, onSearch, onCancelSearch, onActive, onMode, onClose, onPreview, onNext, albumGroup, folderGroup, onGroup, duplicates, onOpenFile, onCover = ()=>{} } = $props();
  let tab=$state(untrack(()=>search?.status==='running'?'matches':'edit')),query=$state(''),bulk=$state(untrack(()=>editor.ids.length>1));
  let selected=$derived(tracks.filter(t=>editor.ids.includes(t.id)));
  let track=$derived(tracks.find(t=>t.id===editor.activeId)||selected[0]);
  let draft=$derived(drafts[track.id]);
  let effective=$derived(effectiveTrack(track,draft));
  let values=$derived(bulkValues(bulk?selected.map(t=>effectiveTrack(t,drafts[t.id])):[effective]));
  let candidates=$derived(search?.candidatesById?.[track.id]||[]);
  let searching=$derived(search?.status==='running');
  let groups=$derived(groupSelection(selected,editor.mode));
  const mainFields=[['title','Title'],['artist','Artist'],['album','Album'],['year','Year'],['genre','Genre']];
  const advanced=[['albumartist','Album artist'],['date','Release date'],['track','Track number'],['tracktotal','Total tracks'],['disc','Disc number'],['disctotal','Total discs'],['composer','Composer'],['comment','Comment']];
  function duration(seconds) { return Math.floor(seconds / 60) + ':' + String(seconds % 60).padStart(2, '0'); }
  function change(field,value,clear=false){onChange({ids:bulk?editor.ids:[track.id],field,value,clear});}
  function find(){tab='matches';onSearch(bulk?editor.ids:[track.id],query);}
  function labelValue(field){return values[field]?.mixed?'':(values[field]?.value??'');}
  let uploadError=$state('');
</script>
<aside class="editor-panel" aria-label="Metadata editor">
  <div class="panel-heading"><h2 id="editor-heading" tabindex="-1">{bulk?'Edit '+selected.length+' tracks':'Edit metadata'}</h2><button class="icon-button" aria-label="Close editor" onclick={onClose}><Icon name="close"/></button></div>
  <div class="editor-track"><Artwork {track} cover={effective.cover} label="Proposed cover" large/><div><h3>{track.tags.title||track.path.split('/').at(-1)}</h3><p>{track.tags.artist||'Unknown artist'} · {track.format}</p></div></div>
  {#if editor.ids.length>1}<div class="editor-scope"><label><input type="checkbox" bind:checked={bulk}/> Edit all {selected.length} selected tracks</label><label for="active-track">Review one track</label><select id="active-track" value={track.id} onchange={e=>{bulk=false;onActive(e.currentTarget.value);}}>{#each selected as t}<option value={t.id}>{t.tags.title||t.path.split('/').at(-1)}</option>{/each}</select><label for="group-mode">Match grouping</label><select id="group-mode" value={editor.mode} onchange={e=>onMode(e.currentTarget.value)}><option value="single">Individual tracks</option><option value="album">Albums</option></select>
  {#if editor.mode==='album'}{#each groups as group}<p class="small">{group.id} · {group.trackIds.length} files{#if group.missingPositions.length} · Missing positions: {group.missingPositions.join(', ')}{/if}</p><details><summary>Review album mapping</summary><ul class="file-results">{#each selected.filter(t=>group.trackIds.includes(t.id)) as member}<li><span>{member.tags.title||'Untitled'}</span><span>{drafts[member.id]?.candidate?.tags.title||'Unmatched'}</span></li>{/each}</ul></details>{/each}{/if}</div>{/if}
  {#if inbox}
    {#each [['album', 'Review album', albumGroup], ['folder', 'Review source folder', folderGroup]] as [kind, label, members]}
      {#if members.length > 1}
        <details class="review-group">
          <summary>{label} · {members.length} tracks</summary>
          <ul class="file-results">{#each members as member (member.id)}
            <li><span>{member.tags.title || member.path.split('/').at(-1)}</span></li>
          {/each}</ul>
          <button disabled={searching} onclick={()=>onGroup(kind)}>Edit group tags</button>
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
  <div class="editor-tabs" aria-label="Editor section"><button class:active={tab==='matches'} aria-pressed={tab==='matches'} onclick={()=>tab='matches'}>Matches</button><button class:active={tab==='edit'} aria-pressed={tab==='edit'} onclick={()=>tab='edit'}>Edit tags</button></div>
  {#if searching}<div class="search-progress" role="status"><p>Finding matches · {search.cursor} of {search.ids.length}</p><progress max={search.ids.length} value={search.cursor}></progress><button class="text-button" onclick={onCancelSearch}>Cancel search</button></div>{/if}
  {#if search?.status==='paused'}<p class="message">Search paused after reload. Resume it from History.</p>{/if}
  {#if tab==='matches'}
    <p class="small">Simulated suggestions. Compare version and duration before choosing.</p>
    <form class="candidate-search" onsubmit={e=>{e.preventDefault();find();}}><label for="candidate-query">Search another match</label><input id="candidate-query" bind:value={query} placeholder="Title or artist" maxlength="500"/><div class="button-row"><button class="primary" disabled={searching}>Find matches</button><button type="button" disabled={searching} onclick={()=>{tab='matches';onSearch(bulk?editor.ids:[track.id],'',true);}}>Fingerprint demo</button></div></form>
    {#if scenario==='provider unavailable'}<p class="message">Spotify is unavailable in this scenario. Other enabled sources are used.</p>{/if}
    {#if !searching&&search&&candidates.length===0}<div class="empty compact"><h3>No matches found</h3><p>You can try another search or edit tags manually.</p><button onclick={()=>tab='edit'}>Edit manually</button></div>{/if}
    <div class="candidates">{#each candidates as candidate}
      <button class="candidate" class:chosen={draft?.candidate?.id===candidate.id} aria-pressed={draft?.candidate?.id===candidate.id} onclick={()=>onPick(track.id,candidate)}>
        <span class="candidate-top"><strong>{candidate.tags.title}</strong><span>Similarity {candidate.score}/100</span></span><span>{candidate.tags.artist} · {candidate.tags.album}</span><span class="small">{candidate.provider} · {candidate.version} · {Math.floor(candidate.duration/60)}:{String(candidate.duration%60).padStart(2,'0')}</span>
        {#if matchNeedsReview(track,candidate)}<span class="warning">Different duration · review this version</span>{/if}
        <span class="candidate-state">{draft?.candidate?.id===candidate.id?'Selected proposal':'Use this match'}</span>
      </button>
    {/each}</div>
  {:else}
    {#if draft?.candidate}<div class="selected-match"><strong>{draft.candidate.provider} · Similarity {draft.candidate.score}/100</strong><span>{draft.candidate.version}</span><button class="text-button" onclick={()=>tab='matches'}>Change match</button></div>{:else}<div class="manual-note">Manual editing · no match needed <button class="text-button" onclick={find}>Find matches</button></div>{/if}
    {#if bulk}<p class="small">Mixed fields stay unchanged until you edit them. A match belongs only to its own track.</p>{/if}
    <div class="metadata-fields">{#each mainFields as [field,label]}
      <div class="field"><div class="field-label"><label for={'tag-'+field}>{label}{#if values[field]?.mixed}<span class="mixed">Mixed</span>{/if}</label><button class="text-button" aria-label={'Clear '+label} onclick={()=>change(field,undefined,true)}>Clear</button></div><input id={'tag-'+field} value={labelValue(field)} placeholder={values[field]?.mixed?'Mixed values · leave unchanged':''} oninput={e=>change(field,e.currentTarget.value)} maxlength="1000"/>{#if draft?.overrides?.[field]!==undefined&&!bulk}<span class="small">Manual override · kept when changing match</span>{/if}</div>
    {/each}</div>
    <details class="advanced-fields"><summary>More metadata & file details</summary>
      {#each advanced as [field,label]}<div class="field"><div class="field-label"><label for={'tag-'+field}>{label}{#if values[field]?.mixed}<span class="mixed">Mixed</span>{/if}</label><button class="text-button" aria-label={'Clear '+label} onclick={()=>change(field,undefined,true)}>Clear</button></div><input id={'tag-'+field} value={labelValue(field)} placeholder={values[field]?.mixed?'Mixed values · leave unchanged':''} oninput={e=>change(field,e.currentTarget.value)} maxlength="2000"/></div>{/each}
      <label class="checkbox-line"><input type="checkbox" checked={!!labelValue('compilation')} onchange={e=>change('compilation',e.currentTarget.checked)}/>Compilation{#if values.compilation?.mixed}<span class="mixed">Mixed</span>{/if}</label><p class="small path">{track.path}</p><p class="small">Source IDs: {JSON.stringify(effective.tags.sourceIds||{})}</p>
    </details>
    <div class="cover-editor"><h3>Embedded cover</h3><div class="cover-pair"><div><Artwork {track} label="Current cover" large/><span class="small">Current</span></div><div><Artwork {track} cover={effective.cover} label="Proposed cover" large/><span class="small">Proposed</span></div></div><label for="cover-upload">Upload a cover</label><input id="cover-upload" type="file" accept="image/png,image/jpeg,image/webp" onchange={async e=>{uploadError='';try{await onCover(e.currentTarget.files?.[0],bulk?editor.ids:[track.id]);}catch(error){uploadError=error.message;}}}/><button class="text-button" onclick={()=>onCover(null,bulk?editor.ids:[track.id])}>Remove cover</button>{#if uploadError}<p class="error" role="alert">{uploadError}</p>{/if}</div>
  {/if}
  {#if inbox && review?.reason}<p class="message warning">{review.reason}</p>{/if}
  {#if inbox && matchNeedsReview(track, draft?.candidate) && draft?.approvedRevision !== track.revision}
    <p class="message warning">The proposed version has a different duration. Compare it before approving.</p>
  {/if}
  <div class="editor-footer">
    {#if inbox}
      {#if !bulk}
        <button disabled={searching} onclick={onNext}>Save &amp; next</button>
        <button class:primary={draft?.approvedRevision !== track.revision} disabled={searching || draft?.approvedRevision === track.revision} onclick={onApprove}>
          {draft?.approvedRevision === track.revision ? 'Metadata approved' : 'Approve metadata'}
        </button>
      {/if}
      <button class:primary={draft?.approvedRevision === track.revision} onclick={()=>onPreview(bulk?editor.ids:[track.id])} disabled={searching}>Move to Music library</button>
    {:else}
      <button class="primary" onclick={()=>onPreview(bulk?editor.ids:[track.id])} disabled={searching}>Preview changes <Icon name="arrow" size={16}/></button>
    {/if}
  </div>
</aside>
