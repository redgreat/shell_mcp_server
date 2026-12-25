<script>
  import {
    Activity,
    Bot,
    FileClock,
    KeyRound,
    LayoutDashboard,
    LogOut,
    Server,
    Shield,
    ShieldCheck,
    Users
  } from "@lucide/svelte";
  import { appState } from "../lib/stores/app.svelte.js";

  const navItems = $derived(
    [
      { id: "dashboard", label: "总览仪表盘", icon: LayoutDashboard, perm: "dashboard:view" },
      { id: "hosts", label: "目标 SSH 主机", icon: Server, perm: "host:read" },
      { id: "users", label: "账号管理", icon: Users, perm: "user:read" },
      { id: "roles", label: "角色与权限", icon: Shield, perm: "role:read" },
      { id: "keys", label: "MCP 访问密钥", icon: KeyRound, perm: "key:read" },
      { id: "permissions", label: "主机授权与策略", icon: ShieldCheck, perm: "permission:read" },
      { id: "audit", label: "审计日志", icon: FileClock, perm: "audit:read" },
      { id: "ai", label: "AI / MCP 接入", icon: Bot, perm: "ai:read" }
    ].filter((item) => !item.perm || appState.hasPermission(item.perm))
  );
</script>

<aside class="sidebar {appState.sidebarCollapsed ? 'collapsed' : ''}">
  <div>
    <div class="brand">
      <div class="brand-icon">
        <Activity size={18} />
      </div>
      {#if !appState.sidebarCollapsed}
        <div>
          <div class="brand-title">Shell MCP Server</div>
          <div class="brand-sub">Linux 统一运维管控台</div>
        </div>
      {/if}
    </div>

    <nav class="nav-list">
      {#each navItems as item (item.id)}
        <button
          type="button"
          class="nav-item {appState.currentView === item.id ? 'active' : ''}"
          onclick={() => appState.navigate(item.id)}
          title={item.label}
        >
          <item.icon size={17} />
          {#if !appState.sidebarCollapsed}
            <span>{item.label}</span>
          {/if}
        </button>
      {/each}
    </nav>
  </div>

  <div style="border-top: 1px solid var(--border-soft); padding-top: 10px;">
    <button type="button" class="nav-item" onclick={() => appState.logout()} title="退出登录">
      <LogOut size={17} />
      {#if !appState.sidebarCollapsed}
        <span>退出登录</span>
      {/if}
    </button>
  </div>
</aside>
