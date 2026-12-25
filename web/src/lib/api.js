const baseUrl = import.meta.env.VITE_API_BASE || "";

/**
 * 统一 REST API 请求封装。
 * - 自动附带 Bearer Token
 * - 解析统一 { code, message, data } 响应结构
 * - 401 自动派发 auth:unauthorized 事件触发登出
 */
export async function request(path, options = {}) {
  const { method = "GET", body, token, params } = options;
  let url = `${baseUrl}${path}`;
  const origin = globalThis.location?.origin;

  if (origin) {
    url = new URL(url, origin).toString();
  }

  if (params) {
    const search = new URLSearchParams();
    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined && value !== null && value !== "") {
        search.set(key, String(value));
      }
    });
    const qs = search.toString();
    if (qs) url += `?${qs}`;
  }

  const headers = {
    "Content-Type": "application/json"
  };

  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch(url, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined
  });

  const payload = await response.json().catch(() => null);

  if (response.status === 401) {
    window.dispatchEvent(new CustomEvent("auth:unauthorized"));
    throw new Error(payload?.message || "登录已失效，请重新登录");
  }

  if (!response.ok) {
    throw new Error(payload?.message || response.statusText || "请求失败");
  }

  if (payload && payload.code && payload.code !== 200) {
    throw new Error(payload.message || "业务处理失败");
  }

  return payload?.data !== undefined ? payload.data : payload;
}
