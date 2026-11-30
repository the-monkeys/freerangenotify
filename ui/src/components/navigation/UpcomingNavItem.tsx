import type { ReactNode } from 'react';
import { Badge } from '../ui/badge';

export function UpcomingNavItem({ label, icon, className, collapsible = false }: { label: string; icon: ReactNode; className: string; collapsible?: boolean }) {
  const hideWhenCollapsed = collapsible ? 'group-data-[collapsible=icon]:hidden' : '';
  return <button type="button" disabled aria-disabled="true" aria-label={`${label} — Upcoming`}
    title={`${label} is an upcoming feature. Existing connections are unchanged.`}
    className={`w-full cursor-not-allowed text-muted-foreground ${className}`}>
    <span aria-hidden="true">{icon}</span>
    <span className={`truncate ${hideWhenCollapsed}`}>{label}</span>
    <Badge variant="outline" className={`ml-auto shrink-0 text-[10px] ${hideWhenCollapsed}`}>Upcoming</Badge>
  </button>;
}
