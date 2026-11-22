<script>
  import { onDestroy } from 'svelte';
  import Icon from './Icon.svelte';

  let { onUpload, onOpenInbox, onExpired } = $props();
  let entries = $state([]);
  let uploading = $state(false);
  let dragging = $state(false);
  const controller = new AbortController();

  let pending = $derived(entries.filter(entry => entry.status === 'ready' || entry.status === 'failed'));
  let published = $derived(entries.some(entry => ['indexed', 'index_pending'].includes(entry.status)));
  const messages = {
    ready: 'Ready',
    sending: 'Uploading…',
    indexing: 'Saving to Inbox…',
    indexed: 'Added to Inbox',
    index_pending: 'File saved. Use Scan folders to update Inbox.',
    duplicate: 'Already in Inbox',
  };

  onDestroy(() => controller.abort());

  function choose(files) {
    if (!uploading && files?.length) entries = Array.from(files, file => ({ file, status: 'ready', progress: 0, error: '' }));
  }

  async function upload() {
    if (uploading) return;
    uploading = true;
    try {
      for (const entry of pending) {
        if (controller.signal.aborted) break;
        entry.status = 'sending';
        entry.progress = 0;
        entry.error = '';
        try {
          const result = await onUpload(entry.file, progress => {
            entry.progress = progress;
            if (progress === 100) entry.status = 'indexing';
          }, controller.signal);
          entry.status = result.status;
        } catch (error) {
          if (controller.signal.aborted) break;
          if (error.status === 401) { onExpired(); break; }
          entry.status = error.code === 'UPLOAD_DUPLICATE' ? 'duplicate' : 'failed';
          entry.error = error.message;
        }
      }
    } finally {
      uploading = false;
    }
  }
</script>

<section class="surface upload">
  <h1>Upload</h1>
  <div class="upload-drop" class:dragging role="region" aria-labelledby="upload-label"
    ondragover={event => { event.preventDefault(); dragging = !uploading; }}
    ondragleave={() => dragging = false}
    ondrop={event => { event.preventDefault(); dragging = false; choose(event.dataTransfer?.files); }}>
    <Icon name="upload" size={24}/>
    <label id="upload-label" for="audio-files">Choose audio files</label>
    <input id="audio-files" type="file" multiple accept="audio/*,.m4a,.mp4,.flac,.wav,.ogg,.opus,.aif,.aiff"
      disabled={uploading} onchange={event => choose(event.currentTarget.files)}/>
    <p class="small">Or drop them here to add them to Inbox.</p>
  </div>
  {#if entries.length}
    <ul class="upload-files" aria-label="Upload results">
      {#each entries as entry (entry)}
        <li>
          <strong>{entry.file.name}</strong>
          <span class:error={entry.status === 'failed'} aria-live="polite">{messages[entry.status] ?? entry.error}</span>
          {#if entry.status === 'sending'}<progress aria-label={'Uploading ' + entry.file.name} max="100" value={entry.progress}></progress>{/if}
        </li>
      {/each}
    </ul>
  {/if}
  <div class="cover-actions">
    <button class="primary" disabled={uploading || !pending.length} onclick={upload}>Upload</button>
    {#if published && !uploading}<button onclick={onOpenInbox}>Open Inbox</button>{/if}
  </div>
</section>
