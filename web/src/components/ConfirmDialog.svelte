<script>
  import Modal from "./Modal.svelte";

  let {
    title = "确认操作",
    message = "确定继续该操作吗？",
    confirmText = "确认",
    danger = false,
    onConfirm = () => {},
    onCancel = () => {}
  } = $props();
</script>

<Modal {title} onClose={onCancel}>
  <p style="margin:0; line-height:1.6; color:var(--text-secondary);">{message}</p>
  {#snippet footer()}
    <button type="button" class="btn-ghost" onclick={onCancel}>取消</button>
    <button type="button" class:btn-danger={danger} onclick={onConfirm}>{confirmText}</button>
  {/snippet}
</Modal>
