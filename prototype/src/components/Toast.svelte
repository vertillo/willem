<script>
  import Icon from './Icon.svelte';
  let { message, onDismiss } = $props();

  $effect(() => {
    if (!message) return;
    const timer = setTimeout(onDismiss, 5000);
    return () => clearTimeout(timer);
  });
</script>

<span class="sr-only" role="status" aria-atomic="true">{message?.text ?? ''}</span>
{#if message}
  <div class="workspace-toast">
    <span aria-hidden="true">{message.text}</span>
    <button class="icon-button" aria-label="Dismiss notification" onclick={onDismiss}><Icon name="close" size={16}/></button>
  </div>
{/if}
