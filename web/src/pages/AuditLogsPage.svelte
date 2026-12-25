<script>
  import { onMount } from "svelte";
  import { Eye, RefreshCw } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import { formatDateTimeShort, formatDuration, RISK_LEVEL_LABELS, STATUS_LABELS } from "../lib/format.js";
  import Modal from "../components/Modal.svelte";
  import Pagination from "../components/Pagination.svelte";
  import StatusBadge from "../components/StatusBadge.svelte";

  let activeTab = $state("exec"); // exec | system
  let execLogs = $state([]);
  let execTotal = $state(0);
  let execPage = $state(1);
  let execStatus = $state("");

  let sysLogs = $state([]);
  let sysTotal = $state(0);
  let sysPage = $state(1);

  let detailLog = $state(null);

  onMount(() => {
    loadExecLogs();
    loadSystemLogs();
  });

  async function loadExecLogs() {
    try {
      const data = await request("/api/audit/logs", {
        token: appState.token,
        params: { page: execPage, page_size: 20, status: execStatus }
      });
      execLogs = data?.data || [];
      execTotal = data?.total || 0;
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function loadSystemLogs() {
    try {
      const data = await request("/api/audit/system-logs", {
        token: appState.token,
        params: { page: sysPage, page_size: 20 }
      });
      sysLogs = data?.data || [];
      sysTotal = data?.total || 0;
    } catch {
      // 忽略
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>审计日志</h2>
    <div class="page-desc">双日志体系：完整留存每次 MCP/SSH 命令执行与拦截详情，以及后台账号与权限变更记录</div>
  </div>
</div>

<div class="tabs">
  <button type="button" class="tab-btn {activeTab === 'exec' ? 'active' : ''}" onclick={() => (activeTab = "exec")}>
    SSH/Shell 执行审计 ({execTotal})
  </button>
  <button type="button" class="tab-btn {activeTab === 'system' ? 'active' : ''}" onclick={() => (activeTab = "system")}>
    后台管理操作日志 ({sysTotal})
  </button>
</div>

{#if activeTab === "exec"}
  <div class="card">
    <div class="toolbar">
      <div class="toolbar-group">
        <select class="select" bind:value={execStatus} onchange={() => { execPage = 1; loadExecLogs(); }}>
          <option value="">全部状态</option>
          <option value="success">成功</option>
          <option value="failed">失败</option>
          <option value="blocked">已拦截</option>
        </select>
        <button type="button" class="btn-ghost" onclick={() => { execPage = 1; loadExecLogs(); }}>
          <RefreshCw size={14} /> 刷新
        </button>
      </div>
    </div>
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>时间</th>
            <th>来源</th>
            <th>目标主机</th>
            <th>工具 / 命令</th>
            <th>状态</th>
            <th>耗时 / 详情</th>
          </tr>
        </thead>
        <tbody>
          {#if !execLogs.length}
            <tr><td colspan="6" class="empty-cell">暂无执行审计日志</td></tr>
          {:else}
            {#each execLogs as row (row.id)}
              <tr>
                <td class="mono nowrap">{formatDateTimeShort(row.created_at)}</td>
                <td class="nowrap">
                  <div class="mono">{row.client_ip}</div>
                  <div class="form-hint mono">{row.key_prefix || "-"}</div>
                </td>
                <td class="nowrap">{row.host_name || "-"}</td>
                <td>
                  <div class="mono" style="white-space:nowrap;">{row.tool_name}</div>
                  <div class="form-hint mono" style="max-width:170px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">{row.command || "-"}</div>
                </td>
                <td class="nowrap">
                  <StatusBadge
                    label={STATUS_LABELS[row.status] || row.status}
                    tone={row.status === "success" ? "success" : row.status === "blocked" ? "warning" : "danger"}
                  />
                  <div class="form-hint">{RISK_LEVEL_LABELS[row.risk_level] || row.risk_level}</div>
                </td>
                <td class="actions-cell">
                  <span class="mono nowrap">{formatDuration(row.duration_ms)}</span>
                  <button type="button" class="btn-ghost btn-icon" title="查看详情" onclick={() => (detailLog = row)}>
                    <Eye size={14} />
                  </button>
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
    <Pagination page={execPage} pageSize={20} total={execTotal} onPageChange={(p) => { execPage = p; loadExecLogs(); }} />
  </div>
{:else}
  <div class="card">
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>时间</th>
            <th>操作人</th>
            <th>操作动作</th>
            <th>资源类型</th>
            <th>资源 ID</th>
            <th>来源 IP</th>
          </tr>
        </thead>
        <tbody>
          {#if !sysLogs.length}
            <tr><td colspan="6" class="empty-cell">暂无后台管理操作日志</td></tr>
          {:else}
            {#each sysLogs as row (row.id)}
              <tr>
                <td class="mono nowrap">{formatDateTimeShort(row.created_at)}</td>
                <td class="mono nowrap">{row.username}</td>
                <td class="mono nowrap">{row.operation}</td>
                <td class="nowrap"><span class="badge badge-muted">{row.resource_type}</span></td>
                <td class="mono nowrap">{row.resource_id ?? "-"}</td>
                <td class="mono nowrap">{row.client_ip}</td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
    <Pagination page={sysPage} pageSize={20} total={sysTotal} onPageChange={(p) => { sysPage = p; loadSystemLogs(); }} />
  </div>
{/if}

{#if detailLog}
  <Modal title="执行审计详情 #{detailLog.id}" wide onClose={() => (detailLog = null)}>
    <div class="form-grid" style="margin-bottom:14px;">
      <div><strong>目标主机：</strong>{detailLog.host_name || "-"}</div>
      <div><strong>工具名称：</strong><span class="mono">{detailLog.tool_name}</span></div>
      <div><strong>客户端 IP：</strong><span class="mono">{detailLog.client_ip}</span></div>
      <div><strong>退出码：</strong><span class="mono">{detailLog.exit_code ?? "-"}</span></div>
    </div>
    {#if detailLog.blocked_reason}
      <p style="color:var(--danger);"><strong>拦截原因：</strong>{detailLog.blocked_reason}</p>
    {/if}
    {#if detailLog.error_message}
      <p style="color:var(--danger);"><strong>错误信息：</strong>{detailLog.error_message}</p>
    {/if}
    <div class="form-field" style="margin-bottom:12px;">
      <div style="font-weight:600;color:var(--text-secondary);">执行命令</div>
      <pre class="code-block">{detailLog.command || "-"}</pre>
    </div>
    <div class="form-field" style="margin-bottom:12px;">
      <div style="font-weight:600;color:var(--text-secondary);">标准输出 (stdout，已脱敏)</div>
      <pre class="code-block">{detailLog.stdout_preview || "(空)"}</pre>
    </div>
    <div class="form-field">
      <div style="font-weight:600;color:var(--text-secondary);">标准错误 (stderr，已脱敏)</div>
      <pre class="code-block">{detailLog.stderr_preview || "(空)"}</pre>
    </div>
  </Modal>
{/if}
