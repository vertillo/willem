<script>
  let { data, loading, error, onPage, onRefresh, onHistory } = $props();

  const names = { scan: 'Library scan', search: 'Find matches', move: 'Move to Music library' };
  const statuses = { complete: 'Completed', failed: 'Failed', partial: 'Partially completed', cancelled: 'Cancelled' };
  const date = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
</script>

<section class="surface notifications" aria-labelledby="notifications-heading">
  <div class="notifications-heading">
    <h1 id="notifications-heading">Notifications</h1>
    <button disabled={loading} onclick={onRefresh}>Refresh</button>
  </div>
  {#if error}<p class="message error" role="alert">{error}</p>{/if}
  {#if loading && !data}
    <p role="status">Loading notifications…</p>
  {:else if data && !data.items.length}
    <p>No notifications yet.</p>
  {:else if data}
    <ul class="notifications-list">
      {#each data.items as item (item.sequence)}
        <li>
          <div class="notification-heading">
            <strong>{names[item.kind]}</strong>
            <time class="small" datetime={item.completedAt}>{date.format(new Date(item.completedAt))}</time>
          </div>
          <p>
            <span class:error={item.status === 'failed'}>{statuses[item.status]}</span>
            {#if item.total > 0} · {item.completed} of {item.total} tracks{/if}
          </p>
          {#if item.message}<p class="small">{item.message}</p>{/if}
          {#if item.kind === 'move'}
            <button class="text-button" onclick={onHistory}>View details</button>
          {/if}
        </li>
      {/each}
    </ul>
    {#if data.nextBefore}
      <button disabled={loading} onclick={() => onPage(data.nextBefore)}>Older notifications</button>
    {/if}
  {/if}
</section>
