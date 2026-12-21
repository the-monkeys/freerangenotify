import type { Workflow } from '../types';

// Dashboard references identify a scope; API credentials must never enter URLs.
export function readDashboardScope(value: string | null): string | null {
  return value && /^dashboard:[a-zA-Z0-9_-]+(?::[a-zA-Z0-9_-]+)?$/.test(value) ? value : null;
}

export function withDashboardScope(path: string, reference: string | null): string {
  const scope = readDashboardScope(reference);
  const separator = path.includes('?') ? '&' : '?';
  return scope ? `${path}${separator}scope=${encodeURIComponent(scope)}` : path;
}

// Linked workflows are visible in the catalog, but triggers and executions
// resolve against the current app. Older list responses may omit app_id.
export function localWorkflows(rows: Workflow[] | undefined, reference?: string | null, fallbackAppId?: string | null) {
  const appId = readDashboardScope(reference ?? null)?.split(':')[1] || fallbackAppId;
  return (rows ?? []).filter(row => !appId || !row.app_id || row.app_id === appId);
}
