<script>
  import Icon from './Icon.svelte';
  import { itemOperation, retryScope } from '../lib/operations.js';
  let { tracks,onOpenFile,history,pendingBatch,pendingSearch,scenario,onResume,onCancel,onUndo,onRetry }=$props();
  let used=$derived(history.reduce((sum,b)=>sum+b.snapshotBytes,0)+(pendingBatch?.snapshotBytes||0));
  let undoId=$derived([...history].reverse().find(b=>b.status!=='undone'&&Object.values(b.results).includes('applied'))?.id);
  function bytes(n){return n>=1e9?(n/1e9).toFixed(2)+' GB':n>=1e6?(n/1e6).toFixed(1)+' MB':(n/1000).toFixed(1)+' kB';}
  function operationName(batch){
    const operations = new Set(batch.items.map(itemOperation));
    if (!batch.operation && operations.size > 1) return 'Legacy operation';
    return batch.operation === 'move' || !batch.operation && operations.has('move')
      ? 'Move to Music library' : 'Edit Music library';
  }
  function retryOptions(batch){
    return ['move', 'library-edit'].map(operation=>retryScope(batch,tracks,operation)).filter(scope=>scope.ids.length);
  }
  function count(batch,status){return Object.values(batch.results).filter(r=>r===status).length;}
</script>
<section class="surface history"><h1>History</h1><p class="muted">Your changes, with a way back.</p>
  <div class="history-quota"><span><strong>{bytes(used)}</strong> of 5 GB undo history</span><span class="small">Oldest completed batches are removed when needed.</span></div>
  {#if scenario==='expired undo'}<p class="message warning">Older snapshots expired in this scenario. Their undo is no longer available.</p>{/if}
  {#if scenario==='near undo quota'}<p class="message">Quota scenario · virtual byte counts, no gigabytes of data are stored in your browser.</p>{/if}
  {#if pendingSearch&&['running','paused'].includes(pendingSearch.status)}
    <section class="active-operation"><h2>Metadata search</h2><p role="status">{pendingSearch.status==='paused'?'Paused · ready to resume':'Finding matches'} · {pendingSearch.cursor} of {pendingSearch.ids.length} tracks</p><progress max={pendingSearch.ids.length||1} value={pendingSearch.cursor}></progress><div class="button-row">{#if pendingSearch.status==='paused'}<button class="primary" onclick={()=>onResume('search')}>Resume search</button>{/if}<button onclick={()=>onCancel('search')}>Cancel search</button></div></section>
  {/if}
  {#if pendingBatch}
    <section class="active-operation"><h2>{operationName(pendingBatch)}</h2><p role="status">{pendingBatch.status==='paused'?'Paused · checkpoint saved':'In progress'} · {pendingBatch.cursor} of {pendingBatch.items.length} tracks</p><progress max={pendingBatch.items.length||1} value={pendingBatch.cursor}></progress><div class="button-row">{#if pendingBatch.status==='paused'}<button class="primary" onclick={()=>onResume('batch')}>Resume operation</button>{/if}<button onclick={()=>onCancel('batch')}>Stop before next file</button></div><p class="small">Completed files remain changed and can be undone after the operation stops.</p></section>
  {/if}
  {#if !history.length&&!pendingBatch&&!pendingSearch}<div class="empty"><Icon name="reset" size={30}/><h2>A clean slate</h2><p>Applied changes will appear here. Start from Inbox.</p></div>{/if}
  <div class="history-list">{#each [...history].reverse() as batch}
    <article class="history-batch"><div class="history-batch-heading"><div><h2>{batch.id==='demo-quota'?'Older demo history':operationName(batch)+' · '+batch.items.length+' tracks'}</h2><p class="small">{new Date(batch.createdAt).toLocaleString()} · {batch.status}</p></div><span class="small">{bytes(batch.snapshotBytes)}</span></div>
      <p class="result-counts"><span class="success">{count(batch,'applied')} applied</span><span class="error">{count(batch,'failed')} failed</span><span>{count(batch,'skipped')} skipped</span>{#if count(batch,'undone')}<span>{count(batch,'undone')} undone</span>{/if}</p>
      {#if batch.items.length}<details><summary>Results per track</summary><ul class="file-results">{#each batch.items as item}<li><span>{item.before.tags.title||item.before.path.split('/').at(-1)}</span><strong class:success={batch.results[item.id]==='applied'} class:error={batch.results[item.id]==='failed'}>{batch.results[item.id]}</strong>{#if batch.errors[item.id]}<p class="small error">{batch.errors[item.id]}</p>{/if}
      {#if batch.results[item.id] === 'failed'}
        {#if tracks.some(track=>track.id===item.id)}
          <button class="text-button" disabled={!!pendingBatch} onclick={()=>onOpenFile(item.id)}>Open track</button>
        {:else}<span class="small">Track unavailable</span>{/if}
      {/if}</li>{/each}</ul></details>{/if}
      <div class="history-actions">{#if batch.id===undoId}<button onclick={onUndo} disabled={!!pendingBatch||pendingSearch?.status==='running'}><Icon name="reset" size={16}/>Undo last operation</button>{/if}{#if count(batch,'failed')}
        {@const retries = retryOptions(batch)}
        {#each retries as scope}
          <button onclick={()=>onRetry(batch,scope.operation)} disabled={!!pendingBatch||pendingSearch?.status==='running'}>
            {retries.length > 1 ? (scope.operation === 'move' ? 'Retry failed moves' : 'Retry failed edits') : 'Review failed files'} · {scope.ids.length}
          </button>
        {:else}<span class="small">The failed files are no longer eligible for this operation.</span>{/each}
      {/if}{#if batch.status==='undone'}<span class="small">Original tags, covers and paths restored.</span>{/if}</div>
    </article>
  {/each}</div>
</section>
