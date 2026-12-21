import type { ReactNode } from 'react';
import { Badge } from '../ui/badge';

export type BizPanelProps = { apiKey: string };

export const paisa = (n = 0) => (n / 100).toFixed(2);

export function statusBadge(status: string): ReactNode {
  if (['active', 'paid', 'success', 'sent', 'accepted'].includes(status)) {
    return <Badge variant="outline" className="border-green-200 bg-green-50 text-green-800 dark:border-green-800 dark:bg-green-950/40 dark:text-green-300">{status}</Badge>;
  }
  const variants: Record<string, 'secondary' | 'destructive' | 'outline'> = {
    trialing: 'secondary',
    open: 'outline',
    draft: 'secondary',
    paused: 'secondary',
    pending: 'secondary',
    expired: 'secondary',
    canceled: 'destructive',
    terminated: 'destructive',
    rejected: 'destructive',
    void: 'destructive',
    failed: 'destructive',
    past_due: 'destructive',
    overdue: 'destructive',
    refunded: 'outline',
    converted: 'outline',
  };
  return <Badge variant={variants[status] || 'secondary'}>{status}</Badge>;
}
