<script>
  import { onMount } from "svelte";
  import { KeyRound, Pencil, Plus, RefreshCw, Trash2 } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import { formatDateTimeShort } from "../lib/format.js";
  import Modal from "../components/Modal.svelte";
  import Pagination from "../components/Pagination.svelte";
  import StatusBadge from "../components/StatusBadge.svelte";

  let items = $state([]);
  let roles = $state([]);
  let total = $state(0);
  let page = $state(1);
  let pageSize = $state(15);
  let keyword = $state("");

  let showModal = $state(false);
  let editingId = $state(null);
  let showResetModal = $state(false);
  let resetUserId = $state(null);
  let resetNewPwd = $state("");

  let form = $state({ username: "", password: "", display_name: "", email: "", role_code: "operator", status: 1 });

  onMount(async () => {
    await Promise.all([loadUsers(), loadRoles()]);
  });

  async function loadRoles() {
    try {
      roles = (await request("/api/roles", { token: appState.token })) || [];
    } catch {
      // 无 role:read 权限时忽略
    }
  }

  async function loadUsers() {
    try {
      const data = await request("/api/users", { token: appState.token, params: { page, page_size: pageSize, keyword } });
      items = data?.data || [];
      total = data?.total || 0;
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  function openCreate() {
    editingId = null;
    form = { username: "", password: "", display_name: "", email: "", role_code: "operator", status: 1 };
    showModal = true;
  }

  function openEdit(row) {
    editingId = row.id;
    form = {
      username: row.username,
      password: "",
      display_name: row.display_name || "",
      email: row.email || "",
      role_code: row.role_code,
      status: row.status
    };
    showModal = true;
  }

  async function saveUser(e) {
    e.preventDefault();
    try {
      if (editingId) {
        await request(`/api/users/${editingId}`, {
          method: "PUT",
          token: appState.token,
          body: { display_name: form.display_name, email: form.email, role_code: form.role_code, status: form.status }
        });
        appState.showToast("账号信息已更新", "success");
      } else {
        await request("/api/users", { method: "POST", token: appState.token, body: form });
        appState.showToast("账号创建成功", "success");
      }
      showModal = false;
      await loadUsers();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function resetPassword(e) {
    e.preventDefault();
    try {
      await request(`/api/users/${resetUserId}/reset-password`, {
        method: "POST",
        token: appState.token,
        body: { new_password: resetNewPwd }
      });
      appState.showToast("密码已重置，该账号旧会话已失效", "success");
      showResetModal = false;
      resetNewPwd = "";
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function deleteUser(row) {
    if (!confirm(`确定删除账号「${row.username}」吗？`)) return;
    try {
      await request(`/api/users/${row.id}`, { method: "DELETE", token: appState.token });
      appState.showToast("账号已删除", "success");
      await loadUsers();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>账号管理</h2>
    <div class="page-desc">创建后台管理账号、分配 RBAC 角色权限，支持随时禁用账号并立即踢出已有会话</div>
  </div>
  {#if appState.hasPermission("user:write")}
    <button type="button" onclick={openCreate}><Plus size={15} /> 新建账号</button>
  {/if}
</div>

<div class="card">
  <div class="toolbar">
    <div class="toolbar-group">
      <input class="input" placeholder="搜索用户名 / 姓名 / 邮箱" bind:value={keyword} onkeydown={(e) => e.key === "Enter" && (page = 1, loadUsers())} />
      <button type="button" class="btn-ghost" onclick={() => { page = 1; loadUsers(); }}><RefreshCw size={14} /> 查询</button>
    </div>
  </div>

  <div class="table-wrap">
    <table>
      <thead>
        <tr>
          <th>用户 / 名称</th>
          <th>邮箱</th>
          <th>分配角色</th>
          <th>状态</th>
          <th>最后登录</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        {#if !items.length}
          <tr><td colspan="6" class="empty-cell">暂无账号数据</td></tr>
        {:else}
          {#each items as row (row.id)}
            <tr>
              <td>
                <div class="mono" style="font-weight:600; white-space:nowrap;">{row.username}</div>
                {#if row.display_name}<div class="form-hint">{row.display_name}</div>{/if}
              </td>
              <td>{row.email || "-"}</td>
              <td class="nowrap"><StatusBadge label={row.role_name || row.role_code} tone="info" /></td>
              <td class="nowrap"><StatusBadge label={row.status === 1 ? "启用" : "禁用"} tone={row.status === 1 ? "success" : "danger"} /></td>
              <td class="mono nowrap">{formatDateTimeShort(row.last_login_at)}</td>
              <td class="actions-cell">
                {#if appState.hasPermission("user:write")}
                  <button type="button" class="btn-ghost btn-icon" title="编辑 / 分配角色" onclick={() => openEdit(row)}>
                    <Pencil size={14} />
                  </button>
                  <button type="button" class="btn-ghost btn-icon" title="重置密码" onclick={() => { resetUserId = row.id; showResetModal = true; }}>
                    <KeyRound size={14} />
                  </button>
                  <button type="button" class="btn-danger btn-icon" title="删除" onclick={() => deleteUser(row)}>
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
  <Pagination {page} {pageSize} {total} onPageChange={(p) => { page = p; loadUsers(); }} />
</div>

{#if showModal}
  <Modal title={editingId ? "编辑账号与角色分配" : "新建后台账号"} onClose={() => (showModal = false)}>
    <form id="user-form" class="form-grid" onsubmit={saveUser}>
      <div class="form-field">
        <label for="u-name">用户名 *</label>
        <input id="u-name" class="input" bind:value={form.username} disabled={Boolean(editingId)} required />
      </div>
      {#if !editingId}
        <div class="form-field">
          <label for="u-pwd">初始密码 *（至少 6 位）</label>
          <input id="u-pwd" class="input" type="password" bind:value={form.password} required minlength="6" />
        </div>
      {/if}
      <div class="form-field">
        <label for="u-display">显示名称</label>
        <input id="u-display" class="input" bind:value={form.display_name} />
      </div>
      <div class="form-field">
        <label for="u-email">邮箱</label>
        <input id="u-email" class="input" type="email" bind:value={form.email} />
      </div>
      <div class="form-field">
        <label for="u-role">分配角色 *</label>
        {#if roles.length}
          <select id="u-role" class="select" bind:value={form.role_code}>
            {#each roles as r (r.code)}
              <option value={r.code}>{r.name} ({r.code})</option>
            {/each}
          </select>
        {:else}
          <input id="u-role" class="input" bind:value={form.role_code} required />
        {/if}
      </div>
      <div class="form-field">
        <label for="u-status">账号状态</label>
        <select id="u-status" class="select" bind:value={form.status}>
          <option value={1}>启用</option>
          <option value={0}>禁用</option>
        </select>
      </div>
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showModal = false)}>取消</button>
      <button type="submit" form="user-form">保存</button>
    {/snippet}
  </Modal>
{/if}

{#if showResetModal}
  <Modal title="重置账号密码" onClose={() => (showResetModal = false)}>
    <form id="reset-form" class="form-field" onsubmit={resetPassword}>
      <label for="r-pwd">新密码（至少 6 位）</label>
      <input id="r-pwd" class="input" type="password" bind:value={resetNewPwd} required minlength="6" />
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showResetModal = false)}>取消</button>
      <button type="submit" form="reset-form">确认重置</button>
    {/snippet}
  </Modal>
{/if}
