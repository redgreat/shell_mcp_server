<script>
  import { onMount } from "svelte";
  import { Copy, KeyRound, Plus, Server, ShieldAlert } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import { formatDateTimeShort } from "../lib/format.js";
  import StatusBadge from "../components/StatusBadge.svelte";

  let stats = $state(null);
  let sysInfo = $state(null);
  let clientInfo = $state(null);
  let loading = $state(true);

  const quickMcpJson = $derived(
    clientInfo?.mcp_servers_json ? JSON.stringify(clientInfo.mcp_servers_json, null, 2) : ""
  );

  onMount(async () => {
    try {
      const [st, info, mcp] = await Promise.all([
        request("/api/dashboard/stats", { token: appState.token }),
        request("/api/system/info", { token: appState.token }),
        request("/api/mcp/client-info", { token: appState.token })
      ]);
      stats = st;
      sysInfo = info;
      clientInfo = mcp;
    } catch (err) {
      appState.showToast(err.message, "error");
    } finally {
      loading = false;
    }
  });

  async function copySnippet() {
    try {
      await navigator.clipboard.writeText(quickMcpJson);
      appState.showToast("已复制 MCP 接入配置", "success");
    } catch {
      appState.showToast("复制失败，请手动复制", "error");
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>总览仪表盘</h2>
    <div class="page-desc">
      在一台 Linux 机器上统一管理 MCP 服务端，经 SSH 代理 AI 安全执行目标主机运维命令
      {#if sysInfo}
        <span class="badge badge-muted" style="margin-left:8px;">v{sysInfo.version}</span>
      {/if}
    </div>
  </div>
  <div class="toolbar-group">
    <button type="button" onclick={() => appState.navigate("hosts")}>
      <Plus size={15} /> 添加目标主机
    </button>
    <button type="button" class="btn-ghost" onclick={() => appState.navigate("keys")}>
      <KeyRound size={15} /> 签发访问密钥
    </button>
  </div>
</div>

<div class="stats-grid">
  <div class="stat-card">
    <span class="stat-label">目标 SSH 主机</span>
    <span class="stat-value">{loading ? "-" : (stats?.host_total ?? 0)}</span>
    <span class="stat-meta">启用中：{stats?.host_active ?? 0} 台</span>
  </div>
  <div class="stat-card">
    <span class="stat-label">MCP 访问密钥</span>
    <span class="stat-value">{loading ? "-" : (stats?.access_key_total ?? 0)}</span>
    <span class="stat-meta">有效启用：{stats?.access_key_active ?? 0} 个</span>
  </div>
  <div class="stat-card">
    <span class="stat-label">近 24h 远程执行</span>
    <span class="stat-value">{loading ? "-" : (stats?.exec_24h_total ?? 0)}</span>
    <span class="stat-meta">失败：{stats?.exec_24h_failed ?? 0} 次</span>
  </div>
  <div class="stat-card">
    <span class="stat-label">近 24h 安全拦截</span>
    <span class="stat-value" style="color:var(--danger);">{loading ? "-" : (stats?.exec_24h_blocked ?? 0)}</span>
    <span class="stat-meta">后台总账号：{stats?.user_total ?? 0} 个</span>
  </div>
</div>

<div class="grid-2">
  <div class="card">
    <div class="card-header">
      <h3 class="card-title"><Server size={16} style="vertical-align:-2px;margin-right:6px;" />最近远程操作审计</h3>
      <button type="button" class="btn-ghost btn-sm" onclick={() => appState.navigate("audit")}>查看全部</button>
    </div>
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>时间</th>
            <th>主机</th>
            <th>工具</th>
            <th>状态</th>
          </tr>
        </thead>
        <tbody>
          {#if !stats?.recent_audit_logs?.length}
            <tr><td colspan="4" class="empty-cell">暂无 SSH/Shell 执行记录</td></tr>
          {:else}
            {#each stats.recent_audit_logs as item (item.id)}
              <tr>
                <td class="mono nowrap">{formatDateTimeShort(item.created_at)}</td>
                <td class="nowrap">{item.host_name || "-"}</td>
                <td class="mono nowrap">{item.tool_name}</td>
                <td class="nowrap">
                  <StatusBadge
                    label={item.status}
                    tone={item.status === "success" ? "success" : item.status === "blocked" ? "warning" : "danger"}
                  />
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </div>

  <div class="card">
    <div class="card-header">
      <h3 class="card-title"><ShieldAlert size={16} style="vertical-align:-2px;margin-right:6px;" />AI 客户端快速接入 (Streamable HTTP)</h3>
      <button type="button" class="btn-ghost btn-sm" onclick={copySnippet}>
        <Copy size={14} /> 复制配置
      </button>
    </div>
    <p class="form-hint" style="margin-top:0;">
      在「MCP 访问密钥」中创建密钥并在「主机授权与策略」中分配目标 Linux 主机权限后，即可在 Cursor / Trae / Claude Code 中接入：
    </p>
    <pre class="code-block">{quickMcpJson || "正在加载接入信息..."}</pre>
  </div>
</div>
