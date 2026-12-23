export function formatDuration(
  startedAt?: string,
  finishedAt?: string,
  createdAt?: string,
): string {
  const start = startedAt || createdAt;
  if (!start) return "—";
  const from = new Date(start).getTime();
  const to = finishedAt ? new Date(finishedAt).getTime() : Date.now();
  if (Number.isNaN(from) || Number.isNaN(to)) return "—";
  const sec = Math.max(0, Math.round((to - from) / 1000));
  if (sec < 60) return `${sec}s`;
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  if (m < 60) return `${m}m ${s}s`;
  const h = Math.floor(m / 60);
  return `${h}h ${m % 60}m`;
}

export function canWrite(role?: string): boolean {
  return role === "admin" || role === "developer";
}

export const READER_HINT = "需要 developer 或 admin";
