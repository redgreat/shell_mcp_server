<script>
  import { onMount } from "svelte";
  import { Copy, Globe, Pause, Play, Plus, RefreshCw, Trash2 } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import { formatDateTimeShort } from "../lib/format.js";
  import Modal from "../components/Modal.svelte";
  import Pagination from "../components/Pagination.svelte";
  import StatusBadge from "../components/StatusBadge.svelte";

  let items = $state([]);
  let users = $state([]);
  let total = $state(0);
  let page = $state(1);
  let pageSize = $state(15);
  let keyword = $state("");

  let showCreateModal = $state(false);
  let createdPlainKey = $state("");
  let form = $state({ name: "", user_id: null, description: "", risk_check_enabled: true });

  let showWhitelistModal = $state(false);
  let activeKey = $state(null);
  let whitelists = $state([]);
  let cidrForm = $state({ cidr: "", description: "" });

  let showClientModal = $state(false);
  let clientSnippet = $state("");

  onMount(async () => {
    await loadKeys();
    try {
      const u = await request("/api/users", { token: appState.token, params: { page: 1, page_size: 100 } });
      users = u?.data || [];
    } catch {
      // 无 user:read 权限时允许不选指定用户
    }
  });

  async function loadKeys() {
    try {
      const data = await request("/api/access-keys", {
        token: appState.token,
        params: { page, page_size: pageSize, keyword }
      });
      items = data?.data || [];
      total = data?.total || 0;
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function createKey(e) {
    e.preventDefault();
    try {
      const res = await request("/api/access-keys", { method: "POST", token: appState.token, body: form });
      createdPlainKey = res.plain_key;
      appState.showToast("访问密钥创建成功（明文仅展示一次）", "success");
      await loadKeys();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function toggleStatus(row) {
    try {
      await request(`/api/access-keys/${row.id}`, {
        method: "PUT",
        token: appState.token,
        body: { status: row.status === 1 ? 0 : 1 }
      });
      appState.showToast(row.status === 1 ? "密钥已禁用" : "密钥已启用", "success");
      await loadKeys();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function rotateKey(row) {
    if (!confirm(`轮换「${row.name}」后旧密钥将立即失效，是否继续？`)) return;
    try {
      const res = await request(`/api/access-keys/${row.id}/rotate`, { method: "POST", token: appState.token });
      createdPlainKey = res.plain_key;
      showCreateModal = true;
      appState.showToast("密钥已轮换，请妥善保存新明文", "success");
      await loadKeys();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function removeKey(row) {
    if (!confirm(`确定删除访问密钥「${row.name}」吗？关联的主机授权与 IP 白名单将同步清理。`)) return;
    try {
      await request(`/api/access-keys/${row.id}`, { method: "DELETE", token: appState.token });
      appState.showToast("访问密钥已删除", "success");
      await loadKeys();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function openWhitelists(row) {
    activeKey = row;
    showWhitelistModal = true;
    cidrForm = { cidr: "", description: "" };
    whitelists = (await request(`/api/access-keys/${row.id}/whitelists`, { token: appState.token })) || [];
  }

  async function addWhitelist(e) {
    e.preventDefault();
    try {
      await request(`/api/access-keys/${activeKey.id}/whitelists`, {
        method: "POST",
        token: appState.token,
        body: cidrForm
      });
      cidrForm = { cidr: "", description: "" };
      whitelists = (await request(`/api/access-keys/${activeKey.id}/whitelists`, { token: appState.token })) || [];
      await loadKeys();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function deleteWhitelist(rule) {
    try {
      await request(`/api/access-keys/${activeKey.id}/whitelists/${rule.id}`, { method: "DELETE", token: appState.token });
      whitelists = whitelists.filter((r) => r.id !== rule.id);
      await loadKeys();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function openClientConfig() {
    try {
      const info = await request("/api/mcp/client-info", { token: appState.token });
      clientSnippet = JSON.stringify(info.mcp_servers_json, null, 2);
      showClientModal = true;
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>MCP 访问密钥管理</h2>
    <div class="page-desc">为 AI 客户端签发访问密钥（库内仅存 SHA-256 哈希），支持绑定归属账号、IP/CIDR 白名单与风险拦截开关</div>
  </div>
  <div class="toolbar-group">
    <button type="button" class="btn-ghost" onclick={openClientConfig}>
      <Copy size={14} /> IDE 接入配置
    </button>
    {#if appState.hasPermission("key:write")}
      <button type="button" onclick={() => { createdPlainKey = ""; form = { name: "", user_id: null, description: "", risk_check_enabled: true }; showCreateModal = true; }}>
        <Plus size={15} /> 新建密钥
      </button>
    {/if}
  </div>
</div>

<div class="card">
  <div class="toolbar">
    <div class="toolbar-group">
      <input class="input" placeholder="搜索名称 / 前缀 / 说明" bind:value={keyword} onkeydown={(e) => e.key === "Enter" && (page = 1, loadKeys())} />
      <button type="button" class="btn-ghost" onclick={() => { page = 1; loadKeys(); }}><RefreshCw size={14} /> 查询</button>
    </div>
  </div>

  <div class="table-wrap">
    <table>
      <thead>
        <tr>
          <th>名称 / 前缀</th>
          <th>归属 / 主机</th>
          <th>IP 白名单</th>
          <th>风险拦截</th>
          <th>状态</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        {#if !items.length}
          <tr><td colspan="6" class="empty-cell">暂无 MCP 访问密钥</td></tr>
        {:else}
          {#each items as row (row.id)}
            <tr>
              <td>
                <div style="font-weight:600; white-space:nowrap;">{row.name}</div>
                <div class="form-hint mono">{row.key_prefix}</div>
              </td>
              <td class="nowrap">
                <div>{row.owner_username || "-"}</div>
                <div class="form-hint">授权 {row.host_count} 台</div>
              </td>
              <td class="nowrap">
                <button type="button" class="btn-ghost btn-sm" title="配置 IP 白名单" onclick={() => openWhitelists(row)}>
                  <Globe size={13} /> {row.ip_rule_count > 0 ? `${row.ip_rule_count} 条` : "全部"}
                </button>
              </td>
              <td class="nowrap"><StatusBadge label={row.risk_check_enabled ? "已开启" : "已关闭"} tone={row.risk_check_enabled ? "success" : "warning"} /></td>
              <td class="nowrap">
                <StatusBadge label={row.status === 1 ? "启用" : "禁用"} tone={row.status === 1 ? "success" : "danger"} />
                <div class="form-hint mono">{formatDateTimeShort(row.last_used_at)}</div>
              </td>
              <td class="actions-cell">
                {#if appState.hasPermission("key:write")}
                  <button type="button" class="btn-ghost btn-icon" title={row.status === 1 ? "禁用" : "启用"} onclick={() => toggleStatus(row)}>
                    {#if row.status === 1}<Pause size={14} />{:else}<Play size={14} />{/if}
                  </button>
                  <button type="button" class="btn-ghost btn-icon" title="轮换密钥" onclick={() => rotateKey(row)}>
                    <RefreshCw size={14} />
                  </button>
                  <button type="button" class="btn-danger btn-icon" title="删除" onclick={() => removeKey(row)}>
                    <Trash2 size={14} />
                  </button>
                {/if}
              </td>
            </tr>
          {/each}
        {/if}
      </tbody>
    </table>
  </div>
  <Pagination {page} {pageSize} {total} onPageChange={(p) => { page = p; loadKeys(); }} />
</div>

{#if showCreateModal}
  <Modal title={createdPlainKey ? "请立即保存访问密钥" : "新建 MCP 访问密钥"} onClose={() => (showCreateModal = false)}>
    {#if createdPlainKey}
      <p class="form-hint" style="margin-top:0;color:var(--warning);">
        出于安全设计，数据库仅保存 SHA-256 哈希，该明文密钥仅在此处展示一次，关闭后无法再次查看：
      </p>
      <pre class="code-block">{createdPlainKey}</pre>
      <button
        type="button"
        style="margin-top:12px;"
        onclick={async () => {
          await navigator.clipboard.writeText(createdPlainKey);
          appState.showToast("已复制到剪贴板", "success");
        }}
      >
        <Copy size={14} /> 复制密钥
      </button>
    {:else}
      <form id="key-form" class="form-grid" onsubmit={createKey}>
        <div class="form-field full">
          <label for="k-name">密钥名称 *</label>
          <input id="k-name" class="input" bind:value={form.name} required placeholder="例如 cursor-ops-bot" />
        </div>
        <div class="form-field">
          <label for="k-owner">归属账号</label>
          <select id="k-owner" class="select" bind:value={form.user_id}>
            <option value={null}>未指定</option>
            {#each users as u (u.id)}
              <option value={u.id}>{u.display_name || u.username} ({u.username})</option>
            {/each}
          </select>
        </div>
        <div class="form-field">
          <label for="k-risk">命令风险拦截</label>
          <select id="k-risk" class="select" bind:value={form.risk_check_enabled}>
            <option value={true}>开启（推荐）</option>
            <option value={false}>关闭</option>
          </select>
        </div>
        <div class="form-field full">
          <label for="k-desc">用途说明</label>
          <input id="k-desc" class="input" bind:value={form.description} placeholder="绑定给哪个 IDE / AI 智能体使用" />
        </div>
      </form>
    {/if}
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showCreateModal = false)}>关闭</button>
      {#if !createdPlainKey}
        <button type="submit" form="key-form">生成密钥</button>
      {/if}
    {/snippet}
  </Modal>
{/if}

{#if showWhitelistModal && activeKey}
  <Modal title="IP/CIDR 白名单 — {activeKey.name}" wide onClose={() => (showWhitelistModal = false)}>
    <p class="form-hint" style="margin-top:0;">
      语义：未添加任何规则时默认允许所有来源 IP；添加至少一条规则后，仅允许命中的客户端 IP 调用该密钥。
    </p>
    {#if appState.hasPermission("key:write")}
      <form class="toolbar" onsubmit={addWhitelist}>
        <div class="toolbar-group" style="flex:1;">
          <input class="input mono" bind:value={cidrForm.cidr} required placeholder="例如 192.168.1.10 或 10.0.0.0/24" style="flex:1;" />
          <input class="input" bind:value={cidrForm.description} placeholder="备注说明" style="flex:1;" />
        </div>
        <button type="submit">添加规则</button>
      </form>
    {/if}
    <div class="table-wrap">
      <table>
        <thead><tr><th>IP / CIDR</th><th>说明</th><th>操作</th></tr></thead>
        <tbody>
          {#if !whitelists.length}
            <tr><td colspan="3" class="empty-cell">未配置规则（当前允许全部 IP）</td></tr>
          {:else}
            {#each whitelists as r (r.id)}
              <tr>
                <td class="mono">{r.cidr}</td>
                <td>{r.description || "-"}</td>
                <td>
                  {#if appState.hasPermission("key:write")}
                    <button type="button" class="btn-danger btn-sm" onclick={() => deleteWhitelist(r)}>删除</button>
                  {/if}
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </Modal>
{/if}

{#if showClientModal}
  <Modal title="AI IDE / Agent MCP 接入配置示例" wide onClose={() => (showClientModal = false)}>
    <p class="form-hint" style="margin-top:0;">将下方配置添加到 Cursor / Trae / Claude Code 的 MCP 配置中，并将 X-Access-Key 替换为您刚生成的明文密钥：</p>
    <pre class="code-block">{clientSnippet}</pre>
  </Modal>
{/if}
