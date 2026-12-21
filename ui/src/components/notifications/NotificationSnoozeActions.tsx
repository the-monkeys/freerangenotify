import { Bell, BellOff } from 'lucide-react';
import { Button } from '../ui/button';

interface Props {
    status: string;
    compact?: boolean;
    onSnooze: (hours: number) => void;
    onUnsnooze: () => void;
}

// Match NotificationService.Snooze without changing the existing Sent policy.
const snoozable = new Set(['pending', 'queued', 'processing', 'sent']);

export function NotificationSnoozeActions({ status, compact = false, onSnooze, onUnsnooze }: Props) {
    const className = compact ? 'min-h-11 min-w-11' : 'min-h-11';
    if (status === 'snoozed') return <Button variant={compact ? 'ghost' : 'outline'} size="sm"
        className={className} aria-label="Unsnooze" title="Unsnooze" onClick={onUnsnooze}>
        <Bell className={compact ? 'h-3.5 w-3.5 text-purple-600' : 'h-3.5 w-3.5 mr-1.5'} />
        {!compact && 'Unsnooze'}
    </Button>;
    if (!snoozable.has(status)) return null;
    return <>{(compact ? [1] : [1, 24]).map(hours => <Button key={hours}
        variant={compact ? 'ghost' : 'outline'} size="sm" className={className}
        aria-label={`Snooze ${hours}h`} title={`Snooze ${hours}h`} onClick={() => onSnooze(hours)}>
        <BellOff className={compact ? 'h-3.5 w-3.5' : 'h-3.5 w-3.5 mr-1.5'} />
        {!compact && `Snooze ${hours}h`}
    </Button>)}</>;
}
