<script>
  import { onMount } from "svelte";
  import { Copy, Plus } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";
  import Modal from "../components/Modal.svelte";
  import StatusBadge from "../components/StatusBadge.svelte";

  let clientInfo = $state(null);
  let configs = $state([]);
  let showModal = $state(false);
  let form = $state({ id: 0, name: "default-llm", provider: "openai", base_url: "https://api.openai.com/v1", api_key: "", model_name: "gpt-4o-mini", is_active: true, timeout_sec: 30 });

  const streamableJson = $derived(clientInfo?.mcp_servers_json ? JSON.stringify(clientInfo.mcp_servers_json, null, 2) : "");
  const sseJson = $derived(clientInfo?.sse_servers_json ? JSON.stringify(clientInfo.sse_servers_json, null, 2) : "");

  onMount(loadAll);

  async function loadAll() {
    try {
      const [info, list] = await Promise.all([
        request("/api/mcp/client-info", { token: appState.token }),
        request("/api/ai/configs", { token: appState.token })
      ]);
      clientInfo = info;
      configs = list || [];
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }

  async function copyText(text, label) {
    try {
      await navigator.clipboard.writeText(text);
      appState.showToast(`已复制${label}`, "success");
    } catch {
      appState.showToast("复制失败", "error");
    }
  }

  function openNew() {
    form = { id: 0, name: "", provider: "openai", base_url: "https://api.openai.com/v1", api_key: "", model_name: "gpt-4o-mini", is_active: true, timeout_sec: 30 };
    showModal = true;
  }

  function openEdit(row) {
    form = {
      id: row.id,
      name: row.name,
      provider: row.provider,
      base_url: row.base_url,
      api_key: "",
      model_name: row.model_name,
      is_active: row.is_active,
      timeout_sec: row.timeout_sec
    };
    showModal = true;
  }

  async function saveAI(e) {
    e.preventDefault();
    try {
      await request("/api/ai/configs", { method: "POST", token: appState.token, body: form });
      appState.showToast("AI 配置已保存", "success");
      showModal = false;
      await loadAll();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }
</script>

<div class="page-header">
  <div>
    <h2>AI / MCP 接入配置</h2>
    <div class="page-desc">支持外部 AI IDE / Agent 通过标准 MCP 协议接入本机 SSH 能力，并预留内置 LLM 服务配置</div>
  </div>
</div>

<div class="grid-2">
  <div class="card">
    <div class="card-header">
      <h3 class="card-title">标准 Streamable HTTP 接入 (推荐)</h3>
      <button type="button" class="btn-ghost btn-sm" onclick={() => copyText(streamableJson, "Streamable HTTP 配置")}>
        <Copy size={14} /> 复制 JSON
      </button>
    </div>
    <div class="form-hint" style="margin-bottom:8px;">端点：<span class="mono">{clientInfo?.streamable_http_url || "/mcp"}</span></div>
    <pre class="code-block">{streamableJson}</pre>
  </div>

  <div class="card">
    <div class="card-header">
      <h3 class="card-title">兼容 SSE 协议接入 (Cursor / Trae 旧版)</h3>
      <button type="button" class="btn-ghost btn-sm" onclick={() => copyText(sseJson, "SSE 配置")}>
        <Copy size={14} /> 复制 JSON
      </button>
    </div>
    <div class="form-hint" style="margin-bottom:8px;">端点：<span class="mono">{clientInfo?.sse_url || "/mcp/sse"}</span></div>
    <pre class="code-block">{sseJson}</pre>
  </div>
</div>

<div class="card">
  <div class="card-header">
    <div>
      <h3 class="card-title">可选：内置 LLM 服务配置</h3>
      <div class="form-hint">用于后续扩展命令风险评估、执行日志智能摘要等服务端内置 AI 能力（API Key 加密落库）</div>
    </div>
    {#if appState.hasPermission("ai:write")}
      <button type="button" class="btn-sm" onclick={openNew}><Plus size={14} /> 新增模型配置</button>
    {/if}
  </div>

  <div class="table-wrap">
    <table>
      <thead>
        <tr>
          <th>配置名称</th>
          <th>服务商</th>
          <th>Base URL</th>
          <th>模型</th>
          <th>API Key</th>
          <th>状态</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        {#if !configs.length}
          <tr><td colspan="7" class="empty-cell">暂未配置内置 LLM 服务（可选功能，不影响 MCP 接入）</td></tr>
        {:else}
          {#each configs as row (row.id)}
            <tr>
              <td style="font-weight:600;">{row.name}</td>
              <td>{row.provider}</td>
              <td class="mono">{row.base_url}</td>
              <td class="mono">{row.model_name}</td>
              <td><StatusBadge label={row.has_api_key ? "已加密存储" : "未设置"} tone={row.has_api_key ? "success" : "warning"} /></td>
              <td><StatusBadge label={row.is_active ? "激活" : "停用"} tone={row.is_active ? "info" : "muted"} /></td>
              <td>
                {#if appState.hasPermission("ai:write")}
                  <button type="button" class="btn-ghost btn-sm" onclick={() => openEdit(row)}>编辑</button>
                {/if}
              </td>
            </tr>
          {/each}
        {/if}
      </tbody>
    </table>
  </div>
</div>

{#if showModal}
  <Modal title={form.id ? "编辑 AI 配置" : "新增 AI 配置"} onClose={() => (showModal = false)}>
    <form id="ai-form" class="form-grid" onsubmit={saveAI}>
      <div class="form-field">
        <label for="ai-name">配置名称 *</label>
        <input id="ai-name" class="input" bind:value={form.name} required />
      </div>
      <div class="form-field">
        <label for="ai-prov">服务商</label>
        <select id="ai-prov" class="select" bind:value={form.provider}>
          <option value="openai">OpenAI 兼容</option>
          <option value="deepseek">DeepSeek</option>
          <option value="anthropic">Anthropic</option>
          <option value="custom">自定义</option>
        </select>
      </div>
      <div class="form-field full">
        <label for="ai-url">API Base URL *</label>
        <input id="ai-url" class="input mono" bind:value={form.base_url} required />
      </div>
      <div class="form-field">
        <label for="ai-model">模型名称 *</label>
        <input id="ai-model" class="input mono" bind:value={form.model_name} required />
      </div>
      <div class="form-field">
        <label for="ai-key">API Key {form.id ? "（留空保持）" : "*"}</label>
        <input id="ai-key" class="input" type="password" bind:value={form.api_key} required={!form.id} />
      </div>
      <div class="form-field">
        <label><input type="checkbox" bind:checked={form.is_active} /> 设为当前激活配置</label>
      </div>
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showModal = false)}>取消</button>
      <button type="submit" form="ai-form">保存</button>
    {/snippet}
  </Modal>
{/if}
