// Dashboard references identify a scope; API credentials must never enter URLs.
export function readDashboardScope(value: string | null): string | null {
  return value && /^dashboard:[a-zA-Z0-9_-]+(?::[a-zA-Z0-9_-]+)?$/.test(value) ? value : null;
}

export function withDashboardScope(path: string, reference: string | null): string {
  const scope = readDashboardScope(reference);
  const separator = path.includes('?') ? '&' : '?';
  return scope ? `${path}${separator}scope=${encodeURIComponent(scope)}` : path;
}
