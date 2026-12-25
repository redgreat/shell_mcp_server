<script>
  import { X } from "@lucide/svelte";

  let { title = "", wide = false, onClose = () => {}, children, footer } = $props();
</script>

<div
  class="modal-backdrop"
  role="presentation"
  onclick={(e) => {
    if (e.target === e.currentTarget) onClose();
  }}
>
  <div class="modal-box {wide ? 'wide' : ''}" role="dialog" aria-modal="true" aria-label={title}>
    <div class="modal-header">
      <h3>{title}</h3>
      <button type="button" class="btn-ghost btn-sm" onclick={onClose} aria-label="关闭">
        <X size={15} />
      </button>
    </div>
    <div class="modal-body">
      {@render children()}
    </div>
    {#if footer}
      <div class="modal-footer">
        {@render footer()}
      </div>
    {/if}
  </div>
</div>
