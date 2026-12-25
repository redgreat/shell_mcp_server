<script>
  import { KeyRound, Moon, PanelLeft, Sun } from "@lucide/svelte";
  import { appState } from "../lib/stores/app.svelte.js";

  let { onOpenPasswordModal = () => {} } = $props();

  const titles = {
    dashboard: "总览仪表盘",
    hosts: "目标 Linux SSH 主机",
    users: "账号与角色分配",
    roles: "RBAC 角色与权限",
    keys: "MCP 访问密钥管理",
    permissions: "主机授权与命令策略",
    audit: "执行与系统审计日志",
    ai: "AI 接入与模型配置"
  };
</script>

<header class="topbar">
  <div class="topbar-left">
    <button type="button" class="btn-ghost btn-sm" onclick={() => appState.toggleSidebar()} title="展开/收起侧栏">
      <PanelLeft size={16} />
    </button>
    <div class="topbar-title">{titles[appState.currentView] || "Shell MCP Server"}</div>
  </div>

  <div class="topbar-right">
    <button type="button" class="btn-ghost btn-sm" onclick={() => appState.toggleTheme()} title="切换主题">
      {#if appState.theme === "dark"}
        <Sun size={15} /> 亮色
      {:else}
        <Moon size={15} /> 暗色
      {/if}
    </button>

    <button type="button" class="btn-ghost btn-sm" onclick={onOpenPasswordModal} title="修改个人密码">
      <KeyRound size={15} /> 改密
    </button>

    <span class="badge badge-info">
      {appState.currentUser?.display_name || appState.currentUser?.username || "-"}
      · {appState.currentUser?.role_name || appState.roleCode}
    </span>
  </div>
</header>
