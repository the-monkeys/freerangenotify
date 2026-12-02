interface HistoryRevalidation<T> {
  read: () => Promise<T>;
  apply: (data: T) => void;
  onError?: () => void;
  isCurrent?: () => boolean;
}

// A bounded series of reads reconciles an accepted record and its worker status.
// Reads stay serial; a stopped view cannot apply late results or start timers.
export function startHistoryRevalidation<T>(options: HistoryRevalidation<T>): () => void {
  const delays = [500, 1000, 2000];
  let stopped = false;
  let attempt = 0;
  let reportedError = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const active = () => !stopped && (options.isCurrent?.() ?? true);
  const read = async () => {
    if (!active()) return;
    try {
      const data = await options.read();
      if (active()) options.apply(data);
    } catch {
      if (active() && !reportedError) {
        reportedError = true;
        options.onError?.();
      }
    } finally {
      if (active() && attempt < delays.length) {
        timer = setTimeout(() => { timer = undefined; void read(); }, delays[attempt++]);
      }
    }
  };
  void read();
  return () => { stopped = true; if (timer !== undefined) clearTimeout(timer); };
}
import type { Notification } from '../types';

// Merge only the newly accepted record. Older acknowledged rows stay intact.
export function upsertCreatedHistory<T extends { notifications: Notification[] | null; total: number }>(
  current: T | null, record: Notification, page: number, pageSize: number,
  filters: { status?: string; channel?: string; from?: string; to?: string },
  acceptedMatches?: Map<string, boolean>,
): T | null {
  if (!current || page !== 1 || pageSize < 1 || !record.notification_id) return current;
  const rows = current.notifications || [];
  const exists = rows.some(row => row.notification_id === record.notification_id);
  const created = Date.parse(record.created_at);
  const matches = (!filters.status || filters.status === 'all' || record.status === filters.status)
    && (!filters.channel || filters.channel === 'all' || record.channel === filters.channel)
    && (!filters.from || created >= Date.parse(filters.from))
    && (!filters.to || created < Date.parse(filters.to) + 86400000);
  // A batch may exceed the visible page. Remember its matching receipts so
  // later polls do not recount records already pushed beyond that page.
  const previouslyMatched = acceptedMatches?.get(record.notification_id) ?? exists;
  acceptedMatches?.set(record.notification_id, matches);
  if (!matches) {
    if (!exists && !previouslyMatched) return current;
    return { ...current, notifications: rows.filter(row => row.notification_id !== record.notification_id), total: Math.max(0, current.total - (previouslyMatched ? 1 : 0)) };
  }
  return {
    ...current,
    notifications: exists ? rows.map(row => row.notification_id === record.notification_id ? record : row) : [record, ...rows].slice(0, pageSize),
    total: current.total + (previouslyMatched ? 0 : 1),
  };
}
