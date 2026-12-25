<script>
  import { onMount } from "svelte";
  import { Plus } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import Modal from "../components/Modal.svelte";

  let roles = $state([]);
  let permissions = $state([]);
  let showModal = $state(false);
  let editingId = $state(null);
  let form = $state({ code: "", name: "", description: "", permission_codes: [] });

  const groupedPerms = $derived.by(() => {
    const map = new Map();
    for (const p of permissions) {
      if (!map.has(p.module)) map.set(p.module, []);
      map.get(p.module).push(p);
    }
    return Array.from(map.entries());
  });

  onMount(loadAll);

  async function loadAll() {
    try {
      const [r, p] = await Promise.all([
        request("/api/roles", { token: appState.token }),
        request("/api/permissions", { token: appState.token })
      ]);
      roles = r || [];
      permissions = p || [];
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  function openCreate() {
    editingId = null;
    form = { code: "", name: "", description: "", permission_codes: ["dashboard:view"] };
    showModal = true;
  }

  function openEdit(role) {
    editingId = role.id;
    form = {
      code: role.code,
      name: role.name,
      description: role.description || "",
      permission_codes: (role.permissions || []).map((p) => p.code)
    };
    showModal = true;
  }

  function togglePerm(code) {
    if (form.permission_codes.includes(code)) {
      form.permission_codes = form.permission_codes.filter((c) => c !== code);
    } else {
      form.permission_codes = [...form.permission_codes, code];
    }
  }

  async function saveRole(e) {
    e.preventDefault();
    try {
      if (editingId) {
        await request(`/api/roles/${editingId}`, { method: "PUT", token: appState.token, body: form });
        appState.showToast("角色权限已更新", "success");
      } else {
        await request("/api/roles", { method: "POST", token: appState.token, body: form });
        appState.showToast("角色已创建", "success");
      }
      showModal = false;
      await loadAll();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function removeRole(role) {
    if (!confirm(`确定删除角色「${role.name}」吗？`)) return;
    try {
      await request(`/api/roles/${role.id}`, { method: "DELETE", token: appState.token });
      appState.showToast("角色已删除", "success");
      await loadAll();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>角色与权限 (RBAC)</h2>
    <div class="page-desc">定义后台角色及其对应的细粒度操作权限点，控制账号可见菜单与接口权限</div>
  </div>
  {#if appState.hasPermission("role:write")}
    <button type="button" onclick={openCreate}><Plus size={15} /> 新建角色</button>
  {/if}
</div>

<div class="grid-2">
  {#each roles as role (role.id)}
    <div class="card">
      <div class="card-header">
        <div>
          <h3 class="card-title">
            {role.name}
            <span class="badge badge-info" style="margin-left:6px;">{role.code}</span>
            {#if role.is_system}
              <span class="badge badge-muted" style="margin-left:4px;">内置</span>
            {/if}
          </h3>
          <div class="form-hint" style="margin-top:4px;">{role.description || "无描述"}</div>
        </div>
        <span class="badge badge-muted">已分配 {role.user_count} 人</span>
      </div>
      <div style="display:flex;flex-wrap:wrap;gap:6px;margin-bottom:14px;">
        {#each role.permissions as p (p.code)}
          <span class="badge badge-muted">{p.name}</span>
        {/each}
      </div>
      {#if appState.hasPermission("role:write")}
        <div class="actions-cell">
          <button type="button" class="btn-ghost btn-sm" onclick={() => openEdit(role)}>配置权限点</button>
          {#if !role.is_system}
            <button type="button" class="btn-danger btn-sm" onclick={() => removeRole(role)}>删除</button>
          {/if}
        </div>
      {/if}
    </div>
  {/each}
</div>

{#if showModal}
  <Modal title={editingId ? "编辑角色与权限" : "新建角色"} wide onClose={() => (showModal = false)}>
    <form id="role-form" class="form-grid" onsubmit={saveRole}>
      <div class="form-field">
        <label for="rc">角色编码 *</label>
        <input id="rc" class="input mono" bind:value={form.code} disabled={Boolean(editingId)} required placeholder="devops" />
      </div>
      <div class="form-field">
        <label for="rn">角色名称 *</label>
        <input id="rn" class="input" bind:value={form.name} required placeholder="DevOps 运维" />
      </div>
      <div class="form-field full">
        <label for="rd">描述</label>
        <input id="rd" class="input" bind:value={form.description} />
      </div>
      <div class="form-field full">
        <div style="font-size:13px;color:var(--text-secondary);font-weight:500;">分配权限点</div>
        <div style="display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;background:var(--surface-subtle);padding:12px;border-radius:8px;border:1px solid var(--border-soft);">
          {#each groupedPerms as [mod, list] (mod)}
            <div>
              <div style="font-weight:700;font-size:12px;color:var(--text-muted);margin-bottom:6px;text-transform:uppercase;">{mod}</div>
              {#each list as p (p.code)}
                <label style="display:flex;align-items:center;gap:6px;padding:3px 0;cursor:pointer;color:var(--text);">
                  <input
                    type="checkbox"
                    checked={form.permission_codes.includes(p.code)}
                    disabled={form.code === "admin"}
                    onchange={() => togglePerm(p.code)}
                  />
                  <span>{p.name}</span>
                  <span class="form-hint mono">({p.code})</span>
                </label>
              {/each}
            </div>
          {/each}
        </div>
      </div>
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showModal = false)}>取消</button>
      <button type="submit" form="role-form">保存</button>
    {/snippet}
  </Modal>
{/if}
