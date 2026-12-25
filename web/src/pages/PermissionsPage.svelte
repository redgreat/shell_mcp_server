<script>
  import { onMount } from "svelte";
  import { Plus, Trash2 } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import { PERM_LEVEL_LABELS } from "../lib/format.js";
  import Modal from "../components/Modal.svelte";
  import StatusBadge from "../components/StatusBadge.svelte";

  let activeTab = $state("grants"); // grants | rules
  let grants = $state([]);
  let rules = $state([]);
  let hosts = $state([]);
  let keys = $state([]);

  let showGrantModal = $state(false);
  let grantForm = $state(defaultGrantForm());

  let showRuleModal = $state(false);
  let ruleForm = $state(defaultRuleForm());

  function defaultGrantForm() {
    return {
      access_key_id: "",
      host_id: "",
      permission_level: "read_only",
      allow_exec: false,
      allow_sftp_read: false,
      allow_sftp_write: false,
      allow_dangerous: false,
      command_allowlist_text: "",
      command_denylist_text: "",
      allowed_paths_text: "",
      max_timeout_sec: 30
    };
  }

  function defaultRuleForm() {
    return {
      id: 0,
      name: "",
      rule_type: "deny",
      pattern: "",
      match_mode: "prefix",
      risk_level: "high",
      action: "block",
      description: "",
      status: 1
    };
  }

  onMount(loadAll);

  async function loadAll() {
    try {
      const [g, r, h, k] = await Promise.all([
        request("/api/host-permissions", { token: appState.token }),
        request("/api/security-rules", { token: appState.token }),
        request("/api/hosts/all", { token: appState.token }),
        request("/api/access-keys", { token: appState.token, params: { page: 1, page_size: 100 } })
      ]);
      grants = g || [];
      rules = r || [];
      hosts = h || [];
      keys = k?.data || [];
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  function splitLines(text) {
    return (text || "")
      .split("\n")
      .map((s) => s.trim())
      .filter(Boolean);
  }

  async function saveGrant(e) {
    e.preventDefault();
    try {
      await request("/api/host-permissions", {
        method: "POST",
        token: appState.token,
        body: {
          access_key_id: Number(grantForm.access_key_id),
          host_id: Number(grantForm.host_id),
          permission_level: grantForm.permission_level,
          allow_exec: grantForm.allow_exec,
          allow_sftp_read: grantForm.allow_sftp_read,
          allow_sftp_write: grantForm.allow_sftp_write,
          allow_dangerous: grantForm.allow_dangerous,
          command_allowlist: splitLines(grantForm.command_allowlist_text),
          command_denylist: splitLines(grantForm.command_denylist_text),
          allowed_paths: splitLines(grantForm.allowed_paths_text),
          max_timeout_sec: Number(grantForm.max_timeout_sec) || 30
        }
      });
      appState.showToast("主机授权策略已保存", "success");
      showGrantModal = false;
      await loadAll();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function removeGrant(row) {
    if (!confirm(`确定撤销「${row.access_key_name}」对主机「${row.host_name}」的授权吗？`)) return;
    try {
      await request(`/api/host-permissions/${row.id}`, { method: "DELETE", token: appState.token });
      appState.showToast("已撤销授权", "success");
      await loadAll();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function saveRule(e) {
    e.preventDefault();
    try {
      await request("/api/security-rules", { method: "POST", token: appState.token, body: ruleForm });
      appState.showToast("安全规则已保存", "success");
      showRuleModal = false;
      await loadAll();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function removeRule(row) {
    if (!confirm(`确定删除安全规则「${row.name}」吗？`)) return;
    try {
      await request(`/api/security-rules/${row.id}`, { method: "DELETE", token: appState.token });
      appState.showToast("安全规则已删除", "success");
      await loadAll();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>主机授权与命令安全策略</h2>
    <div class="page-desc">控制每个 MCP 访问密钥可以登录哪些目标 Linux 主机、执行何种级别命令，以及全局高危命令拦截策略</div>
  </div>
  <div class="toolbar-group">
    {#if appState.hasPermission("permission:write")}
      {#if activeTab === "grants"}
        <button type="button" onclick={() => { grantForm = defaultGrantForm(); showGrantModal = true; }}>
          <Plus size={15} /> 新增主机授权
        </button>
      {:else}
        <button type="button" onclick={() => { ruleForm = defaultRuleForm(); showRuleModal = true; }}>
          <Plus size={15} /> 新增安全规则
        </button>
      {/if}
    {/if}
  </div>
</div>

<div class="tabs">
  <button type="button" class="tab-btn {activeTab === 'grants' ? 'active' : ''}" onclick={() => (activeTab = "grants")}>
    主机级权限分配 ({grants.length})
  </button>
  <button type="button" class="tab-btn {activeTab === 'rules' ? 'active' : ''}" onclick={() => (activeTab = "rules")}>
    全局 Shell 安全规则 ({rules.length})
  </button>
</div>

{#if activeTab === "grants"}
  <div class="card">
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>访问密钥</th>
            <th>目标主机</th>
            <th>权限档位 / 超时</th>
            <th>能力开关</th>
            <th>范围限制</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          {#if !grants.length}
            <tr><td colspan="6" class="empty-cell">暂无主机授权记录</td></tr>
          {:else}
            {#each grants as row (row.id)}
              <tr>
                <td>
                  <div style="font-weight:600; white-space:nowrap;">{row.access_key_name}</div>
                  <div class="form-hint mono">{row.key_prefix}</div>
                </td>
                <td>
                  <div style="font-weight:600; white-space:nowrap;">{row.host_name}</div>
                  <div class="form-hint mono">{row.host_addr}</div>
                </td>
                <td class="nowrap">
                  <StatusBadge
                    label={PERM_LEVEL_LABELS[row.permission_level] || row.permission_level}
                    tone={row.permission_level === "full_exec" ? "warning" : row.permission_level === "restricted_exec" ? "info" : "success"}
                  />
                  <div class="form-hint">{row.max_timeout_sec}s</div>
                </td>
                <td>
                  <div style="display:flex;gap:4px;flex-wrap:wrap;">
                    {#if row.allow_exec}<span class="badge badge-info">执行</span>{/if}
                    {#if row.allow_sftp_read}<span class="badge badge-muted">SFTP读</span>{/if}
                    {#if row.allow_sftp_write}<span class="badge badge-warning">SFTP写</span>{/if}
                    {#if row.allow_dangerous}<span class="badge badge-danger">高危</span>{/if}
                  </div>
                </td>
                <td class="mono" style="font-size:12px;">
                  路径: {row.allowed_paths?.length ? row.allowed_paths.join(", ") : "全部"}
                  <br />
                  白名单: {row.command_allowlist?.length ? row.command_allowlist.join(", ") : "不限"}
                </td>
                <td class="actions-cell">
                  {#if appState.hasPermission("permission:write")}
                    <button type="button" class="btn-danger btn-icon" title="撤销授权" onclick={() => removeGrant(row)}>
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
  </div>
{:else}
  <div class="card">
    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>规则名称</th>
            <th>类型</th>
            <th>匹配模式</th>
            <th>风险等级</th>
            <th>处置动作</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          {#if !rules.length}
            <tr><td colspan="7" class="empty-cell">暂无全局安全规则</td></tr>
          {:else}
            {#each rules as row (row.id)}
              <tr>
                <td>
                  <div style="font-weight:600;">{row.name}</div>
                  <div class="form-hint">{row.description}</div>
                </td>
                <td><StatusBadge label={row.rule_type === "deny" ? "黑名单" : "白名单"} tone={row.rule_type === "deny" ? "danger" : "success"} /></td>
                <td class="mono">{row.match_mode}: {row.pattern}</td>
                <td><StatusBadge label={row.risk_level} tone={row.risk_level === "critical" || row.risk_level === "high" ? "danger" : "warning"} /></td>
                <td><StatusBadge label={row.action === "block" ? "强制拦截" : "仅告警"} tone={row.action === "block" ? "danger" : "info"} /></td>
                <td><StatusBadge label={row.status === 1 ? "启用" : "停用"} tone={row.status === 1 ? "success" : "muted"} /></td>
                <td>
                  {#if appState.hasPermission("permission:write")}
                    <div class="actions-cell">
                      <button type="button" class="btn-ghost btn-sm" onclick={() => { ruleForm = { ...row }; showRuleModal = true; }}>编辑</button>
                      <button type="button" class="btn-danger btn-sm" onclick={() => removeRule(row)}>删除</button>
                    </div>
                  {/if}
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </div>
{/if}

{#if showGrantModal}
  <Modal title="分配目标 SSH 主机权限" wide onClose={() => (showGrantModal = false)}>
    <form id="grant-form" class="form-grid" onsubmit={saveGrant}>
      <div class="form-field">
        <label for="g-key">MCP 访问密钥 *</label>
        <select id="g-key" class="select" bind:value={grantForm.access_key_id} required>
          <option value="">请选择密钥</option>
          {#each keys as k (k.id)}
            <option value={k.id}>{k.name} ({k.key_prefix})</option>
          {/each}
        </select>
      </div>
      <div class="form-field">
        <label for="g-host">目标 Linux 主机 *</label>
        <select id="g-host" class="select" bind:value={grantForm.host_id} required>
          <option value="">请选择主机</option>
          {#each hosts as h (h.id)}
            <option value={h.id}>{h.name} ({h.host})</option>
          {/each}
        </select>
      </div>
      <div class="form-field">
        <label for="g-level">权限档位 *</label>
        <select id="g-level" class="select" bind:value={grantForm.permission_level}>
          <option value="read_only">只读探测 (read_only)</option>
          <option value="restricted_exec">受限执行 (restricted_exec)</option>
          <option value="full_exec">完整执行 (full_exec)</option>
        </select>
      </div>
      <div class="form-field">
        <label for="g-timeout">最大执行超时（秒）</label>
        <input id="g-timeout" class="input" type="number" min="1" max="300" bind:value={grantForm.max_timeout_sec} />
      </div>

      <div class="form-field full">
        <div style="font-size:13px;color:var(--text-secondary);font-weight:500;">细粒度能力开关</div>
        <div class="toolbar-group">
          <label><input type="checkbox" bind:checked={grantForm.allow_exec} /> 允许执行 Shell 命令</label>
          <label><input type="checkbox" bind:checked={grantForm.allow_sftp_read} /> 允许 SFTP 读文件</label>
          <label><input type="checkbox" bind:checked={grantForm.allow_sftp_write} /> 允许 SFTP 写文件</label>
          <label><input type="checkbox" bind:checked={grantForm.allow_dangerous} /> 显式放行高危命令</label>
        </div>
      </div>

      <div class="form-field">
        <label for="g-allow">命令白名单前缀（每行一条，留空不限）</label>
        <textarea id="g-allow" class="textarea mono" bind:value={grantForm.command_allowlist_text} placeholder="systemctl status&#10;docker ps"></textarea>
      </div>
      <div class="form-field">
        <label for="g-deny">命令黑名单关键字（每行一条）</label>
        <textarea id="g-deny" class="textarea mono" bind:value={grantForm.command_denylist_text} placeholder="iptables&#10;userdel"></textarea>
      </div>
      <div class="form-field full">
        <label for="g-paths">允许 SFTP 操作的目录前缀（每行一条，留空不限）</label>
        <textarea id="g-paths" class="textarea mono" bind:value={grantForm.allowed_paths_text} placeholder="/var/log&#10;/opt/app"></textarea>
      </div>
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showGrantModal = false)}>取消</button>
      <button type="submit" form="grant-form">保存授权</button>
    {/snippet}
  </Modal>
{/if}

{#if showRuleModal}
  <Modal title={ruleForm.id ? "编辑安全规则" : "新增全局安全规则"} onClose={() => (showRuleModal = false)}>
    <form id="rule-form" class="form-grid" onsubmit={saveRule}>
      <div class="form-field full">
        <label for="sr-name">规则名称 *</label>
        <input id="sr-name" class="input" bind:value={ruleForm.name} required />
      </div>
      <div class="form-field">
        <label for="sr-type">规则类型</label>
        <select id="sr-type" class="select" bind:value={ruleForm.rule_type}>
          <option value="deny">黑名单 (deny)</option>
          <option value="allow">白名单 (allow)</option>
        </select>
      </div>
      <div class="form-field">
        <label for="sr-mode">匹配方式</label>
        <select id="sr-mode" class="select" bind:value={ruleForm.match_mode}>
          <option value="prefix">前缀匹配 (prefix)</option>
          <option value="regex">正则表达式 (regex)</option>
        </select>
      </div>
      <div class="form-field full">
        <label for="sr-pat">匹配内容 *</label>
        <input id="sr-pat" class="input mono" bind:value={ruleForm.pattern} required placeholder="rm -rf /" />
      </div>
      <div class="form-field">
        <label for="sr-risk">风险等级</label>
        <select id="sr-risk" class="select" bind:value={ruleForm.risk_level}>
          <option value="medium">medium</option>
          <option value="high">high</option>
          <option value="critical">critical</option>
        </select>
      </div>
      <div class="form-field">
        <label for="sr-act">执行动作</label>
        <select id="sr-act" class="select" bind:value={ruleForm.action}>
          <option value="block">强制拦截 (block)</option>
          <option value="warn">仅告警 (warn)</option>
        </select>
      </div>
      <div class="form-field full">
        <label for="sr-desc">规则说明</label>
        <input id="sr-desc" class="input" bind:value={ruleForm.description} />
      </div>
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showRuleModal = false)}>取消</button>
      <button type="submit" form="rule-form">保存规则</button>
    {/snippet}
  </Modal>
{/if}
