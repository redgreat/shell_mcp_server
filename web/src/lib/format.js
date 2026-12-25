export function formatDateTime(value) {
  if (!value) return "-";
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return String(value);
  const pad = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}

/** 表格内使用的紧凑时间格式（省略年份与秒），避免时间列折行挤压其他列。 */
export function formatDateTimeShort(value) {
  if (!value) return "-";
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return String(value);
  const pad = (n) => String(n).padStart(2, "0");
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function formatDuration(ms) {
  if (ms === undefined || ms === null) return "-";
  if (ms >= 5000) return `${(ms / 1000).toFixed(2)}s`;
  return `${ms}ms`;
}

export const PERM_LEVEL_LABELS = {
  read_only: "只读探测",
  restricted_exec: "受限执行",
  full_exec: "完整执行"
};

export const RISK_LEVEL_LABELS = {
  low: "低风险",
  medium: "中风险",
  high: "高风险",
  critical: "严重"
};

export const STATUS_LABELS = {
  success: "成功",
  failed: "失败",
  blocked: "已拦截"
};
