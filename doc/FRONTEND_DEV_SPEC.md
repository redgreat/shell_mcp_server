# Svelte 前端开发规范（`doc/FRONTEND_DEV_SPEC.md`）

本文档约定 **Shell MCP Server** Web 管理后台（`web/`）的技术栈、目录结构、Svelte 5 编码规范、API 交互、权限驱动 UI 与视觉样式标准。所有前端改动必须严格遵守本规范。

---

## 1. 技术栈基线

- **构建工具**：Vite 8 + `@sveltejs/vite-plugin-svelte`
- **UI 框架**：Svelte 5（**强制启用 Runes 模式**，见 `web/svelte.config.js` 的 `compilerOptions.runes: true`）
- **图标库**：`@lucide/svelte`（**禁止引入已弃用的 `lucide-svelte`**）
- **样式方案**：无第三方重型 UI 框架，采用 `web/src/app.css` 中的 CSS 自定义属性设计系统，内置暗色（默认）与亮色双主题切换
- **语言**：原生 JavaScript (ESM) + `.svelte` 单文件组件（与参考项目 `mergewong/web` 保持一致，避免过度工程化）

---

## 2. 目录组织与模块边界

```text
web/
├── index.html                  # 单页入口 HTML
├── package.json
├── vite.config.js              # 构建配置 + 本地开发代理（/api、/mcp、/health → 127.0.0.1:8080）
├── svelte.config.js            # 强制 Svelte 5 runes: true
├── public/
│   └── favicon.svg
└── src/
    ├── main.js                 # mount(App, { target: ... })
    ├── App.svelte              # 根组件：认证守卫、侧栏/顶栏布局、页面切换、全局改密弹窗
    ├── app.css                 # 全局设计系统变量与通用样式类
    ├── lib/
    │   ├── api.js              # 统一 REST API 请求封装（自动携带 Bearer Token、401 登出）
    │   ├── format.js           # 时间、耗时、枚举中文映射工具函数
    │   └── stores/
    │       └── app.svelte.js   # Svelte 5 runes 全局状态（认证、主题、侧栏折叠、Toast、权限判断）
    ├── components/             # 无业务耦合的通用复用组件
    │   ├── Sidebar.svelte      # 权限过滤后的侧边导航栏
    │   ├── Topbar.svelte       # 顶栏标题、主题切换、改密入口、当前角色徽章
    │   ├── Modal.svelte        # 通用弹窗容器
    │   ├── ConfirmDialog.svelte# 危险操作二次确认弹窗
    │   ├── Pagination.svelte   # 统一分页栏
    │   ├── StatusBadge.svelte  # 状态/风险/权限档位徽章
    │   └── Toast.svelte        # 全局轻量消息通知
    └── pages/                  # 按业务域拆分的页面组件
        ├── LoginPage.svelte
        ├── DashboardPage.svelte
        ├── HostsPage.svelte
        ├── UsersPage.svelte
        ├── RolesPage.svelte
        ├── AccessKeysPage.svelte
        ├── PermissionsPage.svelte
        ├── AuditLogsPage.svelte
        └── AISettingsPage.svelte
```

**拆分原则**：
- 每个业务模块独立放在 `src/pages/XxxPage.svelte`，避免像传统单文件应用那样把全部页面状态堆进 `App.svelte`。
- `App.svelte` 只负责应用壳（认证态判断、`onMount` 拉取 `/api/profile` 校验会话、页面视图路由、全局 Toast 与改密弹窗）。
- 新建通用交互组件（如表格空态、操作菜单、搜索栏）统一沉淀到 `src/components/`，禁止在各页面复制粘贴大段重复结构。

---

## 3. 强制 Svelte 5 Runes 编码规范

本项目开启 `compilerOptions: { runes: true }`，**所有新写和修改的组件必须使用 Svelte 5 现代语法**：

| 场景 | 正确写法（必须使用） | 禁止写法（旧版语法） |
|---|---|---|
| 响应式状态 | `let count = $state(0);` | 无响应的普通变量赋值（非 runes） |
| 派生计算值 | `let totalPages = $derived(Math.ceil(total / pageSize));` | 手动在多个函数里重复同步计算 |
| 组件 Props | `let { title = "", onClose = () => {} } = $props();` | `export let title;` |
| 副作用（浏览器 API / 监听） | `$effect(() => { ... })` 或 `onMount(() => { ... })` | 滥用 `$effect` 做可直接 `$derived` 的计算 |
| 事件绑定 | `onclick={() => ...}`、`onchange={...}`、`onsubmit={...}` | `on:click={...}`、`on:submit={...}` |
| 动态 CSS 类 | `class="tab-btn {active ? 'active' : ''}"` | `class:active={active}`（Svelte 5.63+ 已弃用告警） |
| 全局响应式状态 | `src/lib/stores/app.svelte.js` 导出含 `$state` / `$derived` 的类实例 | 传统的 `writable(...)` store 新代码 |
| 动态图标组件 | `<item.icon size={17} />` + 静态 `import { ... } from "@lucide/svelte"` | `{@const Icon = item.icon}`（已弃用告警） |

---

## 4. API 请求与错误处理规范

1. **统一走 `web/src/lib/api.js`**：
   - 禁止在 `.svelte` 组件内直接调用 `window.fetch(...)`。
   - 调用格式统一为：
     ```js
     const data = await request("/api/hosts", {
       method: "GET", // GET | POST | PUT | DELETE
       token: appState.token,
       params: { page, page_size: pageSize, keyword },
       body: { name, host, port }
     });
     ```
2. **响应与 401 处理**：
   - `request()` 已自动解包后端 `{ code, message, data }` 并返回 `data`；遇到 HTTP 401 会自动派发 `auth:unauthorized` 事件，`App.svelte` 统一清理登录态并跳回登录页。
   - 页面内发起的请求必须使用 `try / catch`，通过 `appState.showToast(err.message, "error")` 向用户展示清晰错误，**禁止静默吞错**。
3. **防重复提交与加载态**：
   - 表单提交按钮在异步请求进行中应绑定 `disabled={loading}` 并显示进行中文案。
   - 删除、禁用、轮换密钥、重置密码等不可逆/高影响操作必须先弹出确认（`confirm(...)` 或 `ConfirmDialog`）。

---

## 5. 权限驱动 UI 规范

1. **权限判断统一使用 `appState.hasPermission(code)`**：
   - 侧栏菜单项通过 `perm` 字段过滤（见 `Sidebar.svelte`），无对应权限点的角色不展示该菜单。
   - 页面内「新增」「编辑」「删除」「测试」「轮换」等写操作按钮必须用 `{#if appState.hasPermission("xxx:write")}` 包裹。
2. **默认路由兜底**：
   - 登录后若当前视图对当前角色无权限，应自动回退到 `dashboard`（所有内置角色均有 `dashboard:view`）。
3. **安全边界认知**：
   - 前端隐藏按钮只是用户体验优化，**绝非安全边界**；后端 `middleware.RequirePermission(...)` 才是最终鉴权防线。

---

## 6. 视觉样式与交互规范

1. **双主题兼容**：
   - 所有颜色必须使用 `web/src/app.css` 中定义的 CSS 自定义属性（`--bg`、`--surface`、`--surface-raised`、`--border`、`--text`、`--text-secondary`、`--text-muted`、`--primary`、`--success`、`--warning`、`--danger` 等），**严禁在页面中硬编码 `#fff`、`#000`、`#111` 等固定颜色**，以确保暗色与亮色主题下都清晰可读。
2. **复用既有样式类**：
   - 布局与容器：`.page-header`、`.card`、`.stats-grid`、`.grid-2`、`.toolbar`、`.table-wrap`、`.tabs`
   - 表单与按钮：`.form-grid`、`.form-field`、`.input`、`.select`、`.textarea`、`.btn-ghost`、`.btn-danger`、`.btn-sm`
   - 徽章与代码：`.badge`（配合 `.badge-success` / `.badge-warning` / `.badge-danger` / `.badge-info` / `.badge-muted`）、`.mono`、`.code-block`
3. **表格必备状态**：
   - 列表加载中显示「加载中...」，数据为空时显示清晰的中文空态文案（如「暂无目标主机，请点击右上角新增」），禁止留白。
4. **敏感操作交互**：
   - 新生成的 MCP 访问密钥明文仅展示一次，弹窗内给出醒目提示与一键复制按钮，避免用户丢失。
   - 审计详情中的长命令与 stdout/stderr 输出使用 `<pre class="code-block">` 展示，确保可滚动、可换行、不撑破页面。

---

## 7. 前后端联调与静态产物集成

1. **本地热更新联调**：
   - 先启动 Go 后端监听 `127.0.0.1:8080`。
   - 在 `web/` 下执行 `npm run dev`，访问 `http://127.0.0.1:5173`；`vite.config.js` 已配置将 `/api`、`/mcp`、`/health` 代理到 `http://127.0.0.1:8080`，无需手动配置 CORS 或 `VITE_API_BASE`。
2. **生产构建与 Go 同源托管**：
   - 修改前端代码后，必须执行 `cd web && npm run build` 生成 `web/dist/`。
   - Go 服务启动时会自动托管 `web/dist/` 下的 `/assets`、`/favicon.svg` 并做 SPA `index.html` 兜底；`/api/*` 与 `/mcp*` 绝不进入 SPA 兜底。
3. **依赖安全**：
   - 新增或升级 `web/package.json` 依赖后，应确认 `npm run build` 零告警构建，并尽量保持 `npm audit` 0 漏洞。

---

## 8. 前端提交前验证清单

每次修改前端代码后必须执行：

```bash
cd web
npm run build
```

确认：
- Vite 构建成功退出码为 0；
- 无 Svelte 编译器弃用警告或语法错误；
- `web/dist/` 产物已更新。
