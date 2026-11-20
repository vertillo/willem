<script>
  import { untrack } from 'svelte';
  import Icon from '../components/Icon.svelte';
  let { history, onUndo, onResume, onCancel, onRetry, onOpen, loadFiles, onPage, page = 0 } = $props();
  let files = $state({});
  const label = operation => operation === 'move' ? 'Move to Music library' : 'Edit Music library';
  const bytes = value => value >= 1e9 ? (value / 1e9).toFixed(2) + ' GB' : value >= 1e6 ? (value / 1e6).toFixed(1) + ' MB' : (value / 1000).toFixed(1) + ' kB';

  const requestByBatch = new Map();
  let requestSequence = 0;
  const batchVersion = batch => [batch.status, batch.completed, batch.undoStatus].join('/');

  async function show(batch, offset = 0) {
    const request = ++requestSequence;
    requestByBatch.set(batch.id, request);
    files[batch.id] = { rows: files[batch.id]?.rows || [], offset, version: batchVersion(batch) };
    const rows = await loadFiles(batch.id, offset);
    if (rows && requestByBatch.get(batch.id) === request) files[batch.id].rows = rows;
  }

  function toggleFiles(batch, open) {
    if (open) void show(batch);
    else {
      requestByBatch.delete(batch.id);
      delete files[batch.id];
    }
  }

  $effect(() => {
    for (const batch of history.batches) {
      const file = files[batch.id];
      if (file && file.version !== batchVersion(batch)) untrack(() => void show(batch, file.offset));
    }
  });

  function trackName(track) {
    return [track.tags.artist?.join('; '), track.tags.title?.[0]].filter(Boolean).join(' — ') || track.relativePath;
  }

  function status(batch) {
    if (batch.undoStatus === 'running') return 'Restoring original files';
    if (batch.undoStatus === 'undone') return 'Restored';
    if (batch.undoStatus === 'blocked' || batch.undoStatus === 'partial') return 'Undo blocked. Resolve the file conflict and retry.';
    if (batch.undoStatus === 'expired') return 'Undo expired';
    return batch.status;
  }
</script>

<section class="surface history">
  <h1>History</h1>
  <div class="history-quota"><span><strong>{bytes(history.undoBytes)}</strong> of 5 GB undo history</span>
    <span class="small">Oldest completed batches are removed when needed.</span></div>
  {#if !history.batches.length}
    <div class="empty"><Icon name="reset" size={30}/><h2>No completed operations</h2><p>Applied changes will appear here.</p></div>
  {/if}
  <div class="history-list">
    {#each history.batches as batch (batch.id)}
      <article class="history-batch">
        <div class="history-batch-heading"><div><h2>{label(batch.operation)} · {batch.total} tracks</h2>
          <p class="small">{status(batch)}</p></div><span class="small">{bytes(batch.undoBytes)}</span></div>
        {#if ['running','queued','paused'].includes(batch.status)}
          <p role="status">{batch.completed} of {batch.total}</p><progress max={batch.total || 1} value={batch.completed}></progress>
        {/if}
        {#if batch.message}<p class="small">{batch.message}</p>{/if}
        <details ontoggle={event => { toggleFiles(batch, event.currentTarget.open); }}>
          <summary>Results per track</summary>
          {#if files[batch.id]}
            <ul class="file-results">
              {#each files[batch.id].rows as record (record.item.id)}
                {@const applied = record.stage === 'applied' || record.stage === 'undone'}
                <li><span>{trackName(applied ? record.item.after : record.item.before)}</span>
                  {#if applied}<p class="small">Previous: {trackName(record.item.before)}</p>{/if}
                  <strong class:success={record.stage === 'applied'} class:error={record.stage === 'failed'}>{record.stage}</strong>
                  {#if record.errorMessage}<p class="small error">{record.errorMessage}</p>{/if}
                  {#if record.stage === 'failed'}<button class="text-button" onclick={() => onOpen(record.item.id)}>Open track</button>{/if}
                </li>
              {/each}
            </ul>
            {#if batch.total > 30}<div class="button-row">
              <button disabled={files[batch.id].offset === 0} onclick={() => show(batch, files[batch.id].offset - 30)}>Previous page</button>
              <button disabled={files[batch.id].offset + 30 >= batch.total} onclick={() => show(batch, files[batch.id].offset + 30)}>Next page</button>
            </div>{/if}
          {/if}
        </details>
        <div class="history-actions">
          {#if batch.undoAvailable}<button onclick={() => onUndo(batch.id)}><Icon name="reset" size={16}/>Undo last operation</button>{/if}
          {#if batch.status === 'failed' || batch.status === 'partial'}<button onclick={() => onRetry(batch.id)}>Review failed files</button>{/if}
          {#if batch.status === 'paused'}<button onclick={() => onResume(batch.id)}>Resume operation</button>{/if}
          {#if batch.status === 'running' || batch.status === 'queued'}<button onclick={() => onCancel(batch.id)}>Stop before next file</button>{/if}
        </div>
      </article>
    {/each}
  </div>
  <div class="button-row">
    {#if page > 0}<button onclick={() => onPage(page - 30)}>Newer operations</button>{/if}
    {#if history.batches.length === 30}<button onclick={() => onPage(page + 30)}>Older operations</button>{/if}
  </div>
</section>
