<script>
  let { page = 1, pageSize = 20, total = 0, onPageChange = () => {} } = $props();

  const totalPages = $derived(Math.max(1, Math.ceil(total / pageSize)));
</script>

<div class="pagination">
  <span>共 {total} 条记录，第 {page} / {totalPages} 页</span>
  <div class="toolbar-group">
    <button
      type="button"
      class="btn-ghost btn-sm"
      disabled={page <= 1}
      onclick={() => onPageChange(page - 1)}
    >
      上一页
    </button>
    <button
      type="button"
      class="btn-ghost btn-sm"
      disabled={page >= totalPages}
      onclick={() => onPageChange(page + 1)}
    >
      下一页
    </button>
  </div>
</div>
