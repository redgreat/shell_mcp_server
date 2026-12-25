<script>
  import { CircleAlert, CircleCheck, Info, X } from "@lucide/svelte";
  import { appState } from "../lib/stores/app.svelte.js";
</script>

{#if appState.toast}
  <div class="toast toast-{appState.toast.type}" role="status">
    {#if appState.toast.type === "success"}
      <CircleCheck size={16} />
    {:else if appState.toast.type === "error"}
      <CircleAlert size={16} />
    {:else}
      <Info size={16} />
    {/if}
    <span>{appState.toast.message}</span>
    <button
      type="button"
      class="btn-ghost btn-sm"
      style="padding:2px;border:none;background:transparent;color:inherit;"
      onclick={() => appState.clearToast()}
    >
      <X size={14} />
    </button>
  </div>
{/if}
