<script>
  import Artwork from './Artwork.svelte';
  import Icon from './Icon.svelte';
  let { preview,outsideCount=0,drafts,onFilename,onBack,onApply,busy=false }=$props();
  let moving = $derived(preview.operation === 'move');
  const labels={title:'Title',artist:'Artist',albumartist:'Album artist',album:'Album',year:'Year',date:'Release date',genre:'Genre',track:'Track',tracktotal:'Total tracks',disc:'Disc',disctotal:'Total discs',composer:'Composer',comment:'Comment',compilation:'Compilation',sourceIds:'Source IDs'};
  function text(value){if(value===true)return 'Yes';if(value===false)return 'No';if(value&&typeof value==='object')return JSON.stringify(value);return value||'—';}
  function different(a,b){return JSON.stringify(a)!==JSON.stringify(b);}
</script>
<section class="preview surface">
  <button class="text-button back-button" onclick={onBack}><Icon name="left" size={17}/>Back to edit</button>
  <h1>Review changes</h1><p class="muted">Compare the details before applying. No files have been changed.</p>
  <div class="preview-summary"><strong>{preview.items.length} selected</strong>{#if outsideCount}<span>{outsideCount} outside the current filter</span>{/if}<span>{preview.applicableIds.length} applicable</span><span>{preview.excludedIds.length} excluded</span></div>
  {#each preview.items as item,index (item.id)}
    <details class="preview-item" open={index===0}>
      <summary><span>{item.before.tags.title||item.before.path.split('/').at(-1)}</span><span class={item.errors.length?'error':'success'}>{item.errors.length?'Excluded · '+item.errors.length+' issues':'Ready to apply'}</span></summary>
      <p class="small">{item.before.tags.artist||'Unknown artist'} · {item.before.format}</p>
      {#each item.errors as error}<p class="message error">{error.message}</p>{/each}
      {#each item.warnings as warning}<p class="message warning">{warning.message}</p>{/each}
      <div class="diff-scroll"><table class="diff-table"><thead><tr><th>Field</th><th>Current</th><th>Proposed</th></tr></thead><tbody>
        {#each Object.keys({...item.before.tags,...item.after.tags}) as field}
          <tr class:changed={different(item.before.tags[field],item.after.tags[field])}><th>{labels[field]||field}</th><td>{text(item.before.tags[field])}</td><td>{text(item.after.tags[field])}{#if drafts[item.id]?.overrides?.[field]!==undefined}<span class="small override-note">Manual override</span>{/if}</td></tr>
        {/each}
        <tr class:changed={different(item.before.cover,item.after.cover)}><th>Cover</th><td><Artwork track={item.before} label="Current cover" large/><span class="small">{item.before.cover?'Embedded cover':'No cover'}</span></td><td><Artwork track={item.after} label="Proposed cover" large/><span class="small">{item.after.cover?'Embed this cover':'No cover'}</span></td></tr>
        <tr class:changed={item.before.path!==item.after.path}><th>Path</th><td class="path">{item.before.path}</td><td class="path">{item.after.path}</td></tr>
      </tbody></table></div>
      <div class="filename-field"><label for={'filename-'+item.id}>{moving?'Custom filename (without extension)':'Rename file (optional)'}</label><input id={'filename-'+item.id} value={drafts[item.id]?.filenameOverride??''} placeholder={item.after.path.split('/').at(-1).replace(/\.[^.]+$/,'')} maxlength="220" oninput={e=>onFilename(item.id,e.currentTarget.value)}/><span class="small">{moving?'Leave blank to use the pattern.':'Leave blank to keep the current filename.'} The original extension is kept.</span></div>
    </details>
  {/each}
  <div class="apply-confirmation"><div><strong>Apply to {preview.applicableIds.length} tracks</strong><p>{moving?'Update tags and embedded covers, then rename and move to /music/.':'Update tags and embedded covers in /music/.'} {preview.excludedIds.length} excluded files will stay unchanged. Undo will be available in History.</p></div><button class="primary" disabled={!preview.applicableIds.length||busy} onclick={onApply}>{moving?'Confirm move of':'Confirm changes to'} {preview.applicableIds.length} tracks</button></div>
</section>
