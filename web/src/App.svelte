<script>
  import { onMount } from "svelte";
  import { request } from "./lib/api.js";
  import { appState } from "./lib/stores/app.svelte.js";
  import Sidebar from "./components/Sidebar.svelte";
  import Topbar from "./components/Topbar.svelte";
  import Toast from "./components/Toast.svelte";
  import Modal from "./components/Modal.svelte";
  import LoginPage from "./pages/LoginPage.svelte";
  import DashboardPage from "./pages/DashboardPage.svelte";
  import HostsPage from "./pages/HostsPage.svelte";
  import UsersPage from "./pages/UsersPage.svelte";
  import RolesPage from "./pages/RolesPage.svelte";
  import AccessKeysPage from "./pages/AccessKeysPage.svelte";
  import PermissionsPage from "./pages/PermissionsPage.svelte";
  import AuditLogsPage from "./pages/AuditLogsPage.svelte";
  import AISettingsPage from "./pages/AISettingsPage.svelte";

  let showPwdModal = $state(false);
  let pwdForm = $state({ old_password: "", new_password: "", confirm_password: "" });

  onMount(() => {
    document.documentElement.dataset.theme = appState.theme;

    const onUnauthorized = () => {
      appState.logout();
      appState.showToast("登录状态已过期，请重新登录", "error");
    };
    window.addEventListener("auth:unauthorized", onUnauthorized);

    if (appState.isAuthenticated) {
      refreshProfile();
    }
    return () => window.removeEventListener("auth:unauthorized", onUnauthorized);
  });

  async function refreshProfile() {
    try {
      const profile = await request("/api/profile", { token: appState.token });
      appState.setAuth(appState.token, profile);
      if (appState.currentView === "login") {
        appState.navigate("dashboard");
      }
    } catch {
      // request() 会在 401 时触发 auth:unauthorized
    }
  }

  async function submitPasswordChange(e) {
    e.preventDefault();
    if (pwdForm.new_password !== pwdForm.confirm_password) {
      appState.showToast("两次输入的新密码不一致", "error");
      return;
    }
    try {
      await request("/api/auth/change-password", {
        method: "POST",
        token: appState.token,
        body: { old_password: pwdForm.old_password, new_password: pwdForm.new_password }
      });
      appState.showToast("密码已修改，请牢记新密码", "success");
      showPwdModal = false;
      pwdForm = { old_password: "", new_password: "", confirm_password: "" };
      await refreshProfile();
    } catch (err) {
      appState.showToast(err.message, "error");
    }
  }
</script>

{#if !appState.isAuthenticated}
  <LoginPage />
{:else}
  <div class="layout">
    <Sidebar />
    <div class="main-shell">
      <Topbar onOpenPasswordModal={() => (showPwdModal = true)} />
      <main class="content">
        {#if appState.currentView === "dashboard"}
          <DashboardPage />
        {:else if appState.currentView === "hosts"}
          <HostsPage />
        {:else if appState.currentView === "users"}
          <UsersPage />
        {:else if appState.currentView === "roles"}
          <RolesPage />
        {:else if appState.currentView === "keys"}
          <AccessKeysPage />
        {:else if appState.currentView === "permissions"}
          <PermissionsPage />
        {:else if appState.currentView === "audit"}
          <AuditLogsPage />
        {:else if appState.currentView === "ai"}
          <AISettingsPage />
        {:else}
          <DashboardPage />
        {/if}
      </main>
    </div>
  </div>
{/if}

{#if showPwdModal}
  <Modal title="修改个人密码" onClose={() => (showPwdModal = false)}>
    <form id="pwd-form" class="form-grid" onsubmit={submitPasswordChange}>
      <div class="form-field full">
        <label for="old-pwd">原密码 *</label>
        <input id="old-pwd" class="input" type="password" bind:value={pwdForm.old_password} required />
      </div>
      <div class="form-field full">
        <label for="new-pwd">新密码 *（至少 6 位）</label>
        <input id="new-pwd" class="input" type="password" bind:value={pwdForm.new_password} required minlength="6" />
      </div>
      <div class="form-field full">
        <label for="cfm-pwd">确认新密码 *</label>
        <input id="cfm-pwd" class="input" type="password" bind:value={pwdForm.confirm_password} required minlength="6" />
      </div>
    </form>
    {#snippet footer()}
      <button type="button" class="btn-ghost" onclick={() => (showPwdModal = false)}>取消</button>
      <button type="submit" form="pwd-form">确认修改</button>
    {/snippet}
  </Modal>
{/if}

<Toast />
