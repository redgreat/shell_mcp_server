<script>
  import { onMount } from "svelte";
  import { Pencil, Plus, RefreshCw, Trash2, Wifi } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import { formatDateTimeShort } from "../lib/format.js";
  import Modal from "../components/Modal.svelte";
  import Pagination from "../components/Pagination.svelte";
  import StatusBadge from "../components/StatusBadge.svelte";

  let items = $state([]);
  let total = $state(0);
  let page = $state(1);
  let pageSize = $state(15);
  let keyword = $state("");
  let loading = $state(false);

  let showModal = $state(false);
  let editingId = $state(null);
  let testingId = $state(null);
  let form = $state(defaultHostForm());

  function defaultHostForm() {
    return {
      name: "",
      host: "",
      port: 22,
      username: "root",
      auth_type: "password",
      password: "",
      private_key: "",
      passphrase: "",
      group_name: "default",
      default_workdir: "",
      default_timeout_sec: 30,
      description: "",
      status: 1
    };
  }

  onMount(loadHosts);

  async function loadHosts() {
    loading = true;
    try {
      const data = await request("/api/hosts", {
        token: appState.token,
        params: { page, page_size: pageSize, keyword }
      });
      items = data?.data || [];
      total = data?.total || 0;
    } catch (err) {
      appState.showToast(err.message, "error");
    } finally {
      loading = false;
    }
  }

  function openCreate() {
    editingId = null;
    form = defaultHostForm();
    showModal = true;
  }

  function openEdit(row) {
    editingId = row.id;
    form = {
      name: row.name,
      host: row.host,
      port: row.port,
      username: row.username,
      auth_type: row.auth_type,
      password: "",
      private_key: "",
      passphrase: "",
      group_name: row.group_name || "default",
      default_workdir: row.default_workdir || "",
      default_timeout_sec: row.default_timeout_sec || 30,
      description: row.description || "",
      status: row.status
    };
    showModal = true;
  }

  async function saveHost(e) {
    e.preventDefault();
    try {
      const path = editingId ? `/api/hosts/${editingId}` : "/api/hosts";
      const method = editingId ? "PUT" : "POST";
      await request(path, { method, token: appState.token, body: form });
      appState.showToast(editingId ? "主机配置已更新" : "主机已添加", "success");
      showModal = false;
      await loadHosts();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function testHostByID(row) {
    testingId = row.id;
    try {
      const res = await request(`/api/hosts/${row.id}/test`, { method: "POST", token: appState.token });
      if (res.ok) {
        appState.showToast(`连接成功 (${res.hostname}, ${res.latency_ms}ms)`, "success");
      } else {
        appState.showToast(`连接失败: ${res.message}`, "error");
      }
    } catch (err) {
      appState.showToast(err.message, "error");
    } finally {
      testingId = null;
    }
  }

  async function removeHost(row) {
    if (!confirm(`确定删除目标主机「${row.name}」吗？关联的授权将同步撤销。`)) return;
    try {
      await request(`/api/hosts/${row.id}`, { method: "DELETE", token: appState.token });
      appState.showToast("目标主机已删除", "success");
      await loadHosts();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>目标 Linux SSH 主机</h2>
    <div class="page-desc">集中纳管允许由本 MCP 服务端通过 SSH 远程登录操作的 Linux 目标机器（凭据 AES-256-GCM 加密存储）</div>
  </div>
  {#if appState.hasPermission("host:write")}
    <button type="button" onclick={openCreate}><Plus size={15} /> 新增主机</button>
  {/if}
</div>

<div class="card">
  <div class="toolbar">
    <div class="toolbar-group">
      <input class="input" placeholder="搜索名称 / IP / 用户名" bind:value={keyword} onkeydown={(e) => e.key === "Enter" && (page = 1, loadHosts())} />
      <button type="button" class="btn-ghost" onclick={() => { page = 1; loadHosts(); }}>
        <RefreshCw size={14} /> 查询
      </button>
    </div>
  </div>

  <div class="table-wrap">
    <table>
      <thead>
        <tr>
          <th>主机 / 分组</th>
          <th>地址 / 端口</th>
          <th>用户 / 认证</th>
          <th>状态</th>
          <th>更新时间</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        {#if loading && !items.length}
          <tr><td colspan="6" class="empty-cell">加载中...</td></tr>
        {:else if !items.length}
          <tr><td colspan="6" class="empty-cell">暂无目标主机，请点击右上角新增</td></tr>
        {:else}
          {#each items as row (row.id)}
            <tr>
              <td>
                <div style="font-weight:600; white-space:nowrap;">
                  {row.name}
                  <span class="badge badge-muted" style="margin-left:4px;">{row.group_name || "default"}</span>
                </div>
                {#if row.description}<div class="form-hint">{row.description}</div>{/if}
              </td>
              <td class="mono nowrap">{row.host}:{row.port}</td>
              <td class="nowrap">
                <span class="mono">{row.username}</span>
                <span class="badge badge-muted" style="margin-left:4px;">{row.auth_type === "private_key" ? "私钥" : "密码"}</span>
              </td>
              <td class="nowrap"><StatusBadge label={row.status === 1 ? "启用" : "停用"} tone={row.status === 1 ? "success" : "danger"} /></td>
              <td class="mono nowrap">{formatDateTimeShort(row.updated_at)}</td>
              <td class="actions-cell">
                {#if appState.hasPermission("host:write")}
                  <button type="button" class="btn-ghost btn-icon" title="测试连通性" disabled={testingId === row.id} onclick={() => testHostByID(row)}>
                    <Wifi size={14} />
                  </button>
                  <button type="button" class="btn-ghost btn-icon" title="编辑" onclick={() => openEdit(row)}>
                    <Pencil size={14} />
                  </button>
                  <button type="button" class="btn-danger btn-icon" title="删除" onclick={() => removeHost(row)}>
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

  <Pagination {page} {pageSize} {total} onPageChange={(p) => { page = p; loadHosts(); }} />
</div>

{#if showModal}
  <Modal title={editingId ? "编辑目标 SSH 主机" : "新增目标 SSH 主机"} wide onClose={() => (showModal = false)}>
    <form id="host-form" class="form-grid" onsubmit={saveHost}>
      <div class="form-field">
        <label for="h-name">主机名称 *</label>
        <input id="h-name" class="input" bind:value={form.name} required placeholder="例如 prod-web-01" />
      </div>
      <div class="form-field">
        <label for="h-group">分组</label>
        <input id="h-group" class="input" bind:value={form.group_name} placeholder="default / prod / staging" />
      </div>
      <div class="form-field">
        <label for="h-host">主机地址 / IP *</label>
        <input id="h-host" class="input" bind:value={form.host} required placeholder="10.0.1.20" />
      </div>
      <div class="form-field">
        <label for="h-port">SSH 端口 *</label>
        <input id="h-port" class="input" type="number" min="1" max="65535" bind:value={form.port} required />
      </div>
      <div class="form-field">
        <label for="h-user">SSH 用户名 *</label>
        <input id="h-user" class="input" bind:value={form.username} required placeholder="ubuntu / root / ops" />
      </div>
      <div class="form-field">
        <label for="h-auth">认证方式</label>
        <select id="h-auth" class="select" bind:value={form.auth_type}>
          <option value="password">密码认证</option>
          <option value="private_key">SSH 私钥认证</option>
        </select>
      </div>

      {#if form.auth_type === "password"}
        <div class="form-field full">
          <label for="h-pass">SSH 密码 {editingId ? "（留空则保持不变）" : "*"}</label>
          <input id="h-pass" class="input" type="password" bind:value={form.password} required={!editingId} />
        </div>
      {:else}
        <div class="form-field full">
          <label for="h-key">SSH 私钥 PEM {editingId ? "（留空则保持不变）" : "*"}</label>
          <textarea id="h-key" class="textarea mono" bind:value={form.private_key} required={!editingId} placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"></textarea>
        </div>
        <div class="form-field full">
          <label for="h-phrase">私钥口令（可选）</label>
          <input id="h-phrase" class="input" type="password" bind:value={form.passphrase} />
        </div>
      {/if}

      <div class="form-field">
        <label for="h-workdir">默认工作目录（可选）</label>
        <input id="h-workdir" class="input mono" bind:value={form.default_workdir} placeholder="/opt/app" />
      </div>
      <div class="form-field">
        <label for="h-timeout">默认超时（秒）</label>
        <input id="h-timeout" class="input" type="number" min="1" max="300" bind:value={form.default_timeout_sec} />
      </div>
      <div class="form-field full">
        <label for="h-desc">备注说明</label>
        <input id="h-desc" class="input" bind:value={form.description} placeholder="业务用途说明" />
      </div>
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showModal = false)}>取消</button>
      <button type="submit" form="host-form">保存</button>
    {/snippet}
  </Modal>
{/if}
