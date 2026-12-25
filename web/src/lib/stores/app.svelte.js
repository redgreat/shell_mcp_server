const TOKEN_KEY = "shell_mcp_token";
const USER_KEY = "shell_mcp_user";
const THEME_KEY = "shell_mcp_theme";
const SIDEBAR_KEY = "shell_mcp_sidebar_collapsed";

function readJSON(key, fallback) {
  try {
    const raw = localStorage.getItem(key);
    return raw ? JSON.parse(raw) : fallback;
  } catch {
    return fallback;
  }
}

class AppState {
  token = $state(localStorage.getItem(TOKEN_KEY) || "");
  currentUser = $state(readJSON(USER_KEY, null));
  currentView = $state(localStorage.getItem(TOKEN_KEY) ? "dashboard" : "login");
  theme = $state(localStorage.getItem(THEME_KEY) || "dark");
  sidebarCollapsed = $state(localStorage.getItem(SIDEBAR_KEY) === "true");
  toast = $state(null);

  isAuthenticated = $derived(Boolean(this.token));
  roleCode = $derived(this.currentUser?.role_code || "");
  permissionSet = $derived(new Set(this.currentUser?.permissions || []));

  toastTimer = null;

  setAuth(token, user) {
    this.token = token || "";
    this.currentUser = user || null;
    if (token) {
      localStorage.setItem(TOKEN_KEY, token);
    } else {
      localStorage.removeItem(TOKEN_KEY);
    }
    if (user) {
      localStorage.setItem(USER_KEY, JSON.stringify(user));
    } else {
      localStorage.removeItem(USER_KEY);
    }
  }

  logout() {
    this.setAuth("", null);
    this.currentView = "login";
  }

  navigate(view) {
    this.currentView = view;
  }

  toggleTheme() {
    this.theme = this.theme === "dark" ? "light" : "dark";
    localStorage.setItem(THEME_KEY, this.theme);
    document.documentElement.dataset.theme = this.theme;
  }

  toggleSidebar() {
    this.sidebarCollapsed = !this.sidebarCollapsed;
    localStorage.setItem(SIDEBAR_KEY, String(this.sidebarCollapsed));
  }

  hasPermission(code) {
    if (this.roleCode === "admin") return true;
    return this.permissionSet.has(code);
  }

  showToast(message, type = "info") {
    if (this.toastTimer) clearTimeout(this.toastTimer);
    this.toast = { message, type, id: Date.now() };
    this.toastTimer = setTimeout(() => {
      this.toast = null;
    }, 3200);
  }

  clearToast() {
    this.toast = null;
  }
}

export const appState = new AppState();
