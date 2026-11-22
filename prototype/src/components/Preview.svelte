<script>
  import Artwork from './Artwork.svelte';
  import Icon from './Icon.svelte';
  let { preview,bulkApprovalIds,outsideCount=0,drafts,onFilename,onBack,onApply,onApprove,busy=false,remote=null }=$props();
  let moving = $derived(preview.operation === 'move');
  let readyCount = $derived(remote?.ready ?? preview.applicableIds.length);
  let approvalCount = $derived(remote?.needsApproval ?? preview.approvalRequiredIds.length);
  let total=$derived(remote?.total ?? preview.items.length);
  let blocked=$derived(remote?.blocked ?? preview.excludedIds.length-approvalCount);
  let proposals=$derived(remote?.bulkApprovable ?? bulkApprovalIds.length);
  const labels={title:'Title',artist:'Artist',albumartist:'Album artist',album:'Album',year:'Year',date:'Release date',genre:'Genre',track:'Track',tracktotal:'Total tracks',disc:'Disc',disctotal:'Total discs',composer:'Composer',comment:'Comment',compilation:'Compilation',sourceIds:'Source IDs'};
  function text(value){if(value===true)return 'Yes';if(value===false)return 'No';if(value&&typeof value==='object')return JSON.stringify(value);return value||'—';}
  function different(a,b){return JSON.stringify(a)!==JSON.stringify(b);}
  function duration(seconds){if(!seconds)return '—';return Math.floor(seconds/60)+':'+String(seconds%60).padStart(2,'0');}
</script>
<section class="preview surface">
  <button class="text-button back-button" onclick={onBack}><Icon name="left" size={17}/>Back to edit</button>
  <h1>{moving?'Review move':'Review changes'}</h1>
  <p class="muted">{moving?'Compare the changes and approve metadata before confirming the move.':'Compare the details before applying. No files have been changed.'}</p>
  <div id="preview-summary" class="preview-summary" tabindex="-1" aria-live="polite"><strong>{total} selected</strong>{#if outsideCount}<span>{outsideCount} outside the current filter</span>{/if}
    {#if moving}<span>{approvalCount} need approval</span><span>{readyCount} ready to move</span><span>{blocked} blocked</span>
    {:else}<span>{readyCount} applicable</span><span>{blocked} excluded</span>{/if}
  </div>
  {#key remote?.openTrack === null}
  {#each preview.items as item,index (item.id)}
    {@const needsApproval = preview.approvalRequiredIds.includes(item.id)}
    <details class="preview-item" open={remote?.openTrack === undefined ? index===0 : item.id === remote.openTrack}>
      <summary id={'preview-summary-'+item.id}><span>{item.before.tags.title||item.before.path.split('/').at(-1)}</span><span class="status-label" class:warning={needsApproval} class:error={!needsApproval&&item.errors.length} class:success={!item.errors.length}><Icon name={needsApproval?'edit':item.errors.length?'warning':'check'} size={16}/>{needsApproval?'Needs approval':item.errors.length?(moving?'Blocked':`Excluded · ${item.errors.length} issues`):(moving?'Ready to move':'Ready to apply')}</span></summary>
      <p class="small">{item.before.tags.artist||'Unknown artist'} · {item.before.format}</p>
      {#if drafts[item.id]?.candidate}
        {@const candidate = drafts[item.id].candidate}
        <p class="small source-label"><Icon name={candidate.provider} size={16}/>{[candidate.provider, candidate.version?.trim(), `Similarity ${candidate.score}/100`].filter(Boolean).join(' · ')}</p>
        {#if item.warnings.some(warning=>warning.code==='VERSION_DIFFERENCE')}
          <p class="small">{duration(item.before.duration)} current · {duration(candidate.duration)} proposed</p>
        {/if}
      {/if}
      {#each item.errors.filter(error=>error.code!=='APPROVAL_REQUIRED') as error}<p class="message error">{error.message}</p>{/each}
      {#each item.warnings as warning}<p class="message warning">{warning.message}</p>{/each}
      <div class="diff-scroll"><table class="diff-table"><thead><tr><th>Field</th><th>In file</th><th>{moving ? 'After move' : 'Proposed'}</th></tr></thead><tbody>
        {#each Object.keys({...item.before.tags,...item.after.tags}) as field}
          <tr class:changed={different(item.before.tags[field],item.after.tags[field])}><th>{labels[field]||field}</th><td>{text(item.before.tags[field])}</td><td>{item.before.tags[field] !== undefined && item.after.tags[field] === undefined ? 'Remove tag' : text(item.after.tags[field])}{#if drafts[item.id]?.overrides?.[field]!==undefined}<span class="small override-note">Manual override</span>{/if}</td></tr>
        {/each}
        <tr class:changed={item.coverChange ? item.coverChange !== 'unchanged' : different(item.before.cover,item.after.cover)}>
          <th>Cover</th>
          <td><Artwork track={item.before} label="Cover in file" large showLoadError/><span class="small">{item.before.cover ? 'Embedded cover' : 'No cover'}</span></td>
          <td><Artwork track={item.after} label={moving ? 'Cover after move' : 'Cover after changes'} large showLoadError/><span class="small">{item.coverChange === 'removed' ? 'Remove cover' : item.after.cover ? (item.coverChange === 'unchanged' ? 'Keep embedded cover' : 'Embed this cover') : 'No cover'}</span></td>
        </tr>
        <tr class:changed={item.before.path!==item.after.path}><th>Path</th><td class="path">{item.before.path}</td><td class="path">{item.after.path}</td></tr>
      </tbody></table></div>
      <div class="filename-field"><label for={'filename-'+item.id}>{moving?'Custom filename (without extension)':'Rename file (optional)'}</label><input id={'filename-'+item.id} value={drafts[item.id]?.filenameOverride??''} placeholder={item.after.path.split('/').at(-1).replace(/\.[^.]+$/,'')} maxlength="220" oninput={e=>{if(!remote)onFilename(item.id,e.currentTarget.value);}} onchange={e=>{if(remote)onFilename(item.id,e.currentTarget.value);}}/><span class="small">{moving?'Leave blank to use the pattern.':'Leave blank to keep the current filename.'} The original extension is kept.</span></div>
      {#if needsApproval}<button class="preview-approve" disabled={busy} onclick={()=>onApprove(item.id)}><Icon name="check" size={16}/>Approve this track</button>{/if}
    </details>
  {/each}
  {/key}
  {#if remote && total>30}<div class="button-row"><button disabled={busy || remote.offset===0} onclick={()=>remote.turn(-1)}>Previous page</button><button disabled={busy || remote.offset+30>=total} onclick={()=>remote.turn(1)}>Next page</button></div>{/if}
  <div class="apply-confirmation"><div><strong>{moving?'Move':'Apply to'} {readyCount} {readyCount===1?'track':'tracks'}</strong><p>{moving?'Update tags and embedded covers, then rename and move to /music/.':'Update tags and embedded covers in /music/.'} {#if blocked+approvalCount}{blocked+approvalCount} tracks will stay {moving?'in Inbox.':'unchanged.'} {/if}Undo will be available in History.</p></div>
    <div class="preview-actions">
      {#if moving && proposals}<button disabled={busy} onclick={()=>onApprove()}><Icon name="check" size={16}/>Approve {proposals} {proposals===1?'proposal':'proposals'}</button>{/if}
      <button class="primary" disabled={!readyCount||busy} onclick={onApply}>{moving ? 'Move to Music library' : 'Apply changes'}</button>
    </div>
  </div>
</section>
