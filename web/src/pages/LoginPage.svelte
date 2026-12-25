<script>
  import { ShieldAlert } from "@lucide/svelte";
  import { request } from "../lib/api.js";
  import { appState } from "../lib/stores/app.svelte.js";

  let username = $state("admin");
  let password = $state("");
  let loading = $state(false);
  let errorMsg = $state("");

  async function handleSubmit(e) {
    e.preventDefault();
    errorMsg = "";
    loading = true;
    try {
      const data = await request("/api/auth/login", {
        method: "POST",
        body: { username, password }
      });
      appState.setAuth(data.token, data.user);
      appState.navigate("dashboard");
      appState.showToast("登录成功", "success");
    } catch (err) {
      errorMsg = err.message || "登录失败";
    } finally {
      loading = false;
    }
  }
</script>

<div class="login-wrap">
  <form class="login-card" onsubmit={handleSubmit}>
    <div class="brand-icon" style="width:42px;height:42px;">
      <ShieldAlert size={22} />
    </div>
    <h1>Shell MCP Server</h1>
    <div class="login-sub">Linux 统一 SSH/Shell 运维 MCP 服务端管理后台</div>

    {#if errorMsg}
      <div class="badge badge-danger" style="display:flex;border-radius:8px;padding:9px 12px;margin-bottom:14px;">
        {errorMsg}
      </div>
    {/if}

    <div class="form-field" style="margin-bottom:14px;">
      <label for="username">管理员 / 账号</label>
      <input id="username" class="input" bind:value={username} autocomplete="username" required />
    </div>

    <div class="form-field" style="margin-bottom:20px;">
      <label for="password">密码</label>
      <input id="password" class="input" type="password" bind:value={password} autocomplete="current-password" required />
    </div>

    <button type="submit" disabled={loading} style="width:100%;padding:10px;">
      {loading ? "正在登录..." : "登录管控平台"}
    </button>

    <p class="form-hint" style="margin-top:16px;text-align:center;">
      首次启动默认管理员：admin / admin123（登录后请立即修改）
    </p>
  </form>
</div>
