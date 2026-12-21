import React from 'react';
import { Link } from 'react-router-dom';
import type { ExecutionStatus, StepResult, StepResultStatus } from '../../types';
import { CheckCircle2, XCircle, Clock, Loader2, SkipForward, ExternalLink } from 'lucide-react';
import { formatDuration } from '../../lib/utils';

interface ExecutionTimelineProps {
    stepResults: Record<string, StepResult>;
    /** When provided, notification_id becomes a link to app notifications tab */
    appId?: string;
    executionStatus?: ExecutionStatus;
    environmentId?: string;
}

const statusConfig: Record<StepResultStatus, { icon: React.ElementType; color: string; label: string }> = {
    completed: { icon: CheckCircle2, color: 'text-emerald-500', label: 'Completed' },
    failed:    { icon: XCircle,      color: 'text-red-500',     label: 'Failed' },
    running:   { icon: Loader2,      color: 'text-blue-500',    label: 'Running' },
    pending:   { icon: Clock,        color: 'text-muted-foreground', label: 'Pending' },
    skipped:   { icon: SkipForward,  color: 'text-amber-500',   label: 'Skipped' },
};

const ExecutionTimeline: React.FC<ExecutionTimelineProps> = ({ stepResults, appId, executionStatus, environmentId }) => {
    const environmentQuery = environmentId && environmentId !== 'default'
        ? `&environment=${encodeURIComponent(environmentId)}` : '';
    const entries = Object.entries(stepResults).sort(
        ([, a], [, b]) => (a.started_at || '').localeCompare(b.started_at || '')
    );

    if (entries.length === 0) {
        return (
            <p className="text-sm text-muted-foreground py-4">No step results yet.</p>
        );
    }

    return (
        <div className="relative pl-6">
            {/* Vertical line */}
            <div className="absolute left-[11px] top-2 bottom-2 w-px bg-border" />

            {entries.map(([stepId, result], index) => {
                // The last stored step can still be running when cancellation stops the execution.
                const cancelled = executionStatus === 'cancelled' && result.status === 'running';
                const cfg = cancelled
                    ? { icon: XCircle, color: 'text-muted-foreground', label: 'Cancelled' }
                    : statusConfig[result.status] || statusConfig.pending;
                const Icon = cfg.icon;
                const duration = result.started_at && result.completed_at
                    ? formatDuration(result.started_at, result.completed_at)
                    : null;
                const isCompleted = result.status === 'completed';
                const isFailed = result.status === 'failed';

                return (
                    <div
                        key={stepId}
                        className={`relative flex items-start gap-3 pb-5 last:pb-0 rounded-r-lg pr-2 py-2 ${
                            isCompleted
                                ? 'bg-emerald-50 dark:bg-emerald-950/30 border-l-2 border-l-emerald-500'
                                : isFailed
                                    ? 'bg-red-50 dark:bg-red-950/30 border-l-2 border-l-red-500'
                                    : ''
                        }`}
                    >
                        {/* Dot / Icon */}
                        <div className={`absolute -left-6 mt-0.5 flex items-center justify-center w-[22px] h-[22px] rounded-full bg-background border-2 ${isCompleted ? 'border-emerald-500' : isFailed ? 'border-red-500' : 'border-border'} ${cfg.color}`}>
                            <Icon className={`h-3.5 w-3.5 ${!cancelled && result.status === 'running' ? 'animate-spin' : ''}`} />
                        </div>

                        {/* Content */}
                        <div className="min-w-0 flex-1">
                            <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                                <span className="text-sm font-medium text-foreground">
                                    Step {index + 1}
                                </span>
                                <span className="font-mono text-xs text-muted-foreground [overflow-wrap:anywhere]">
                                    {result.step_id}
                                </span>
                            </div>

                            <div className="flex flex-wrap items-center gap-3 mt-0.5">
                                <span className={`text-xs font-medium ${cfg.color}`}>
                                    {cfg.label}
                                </span>
                                {duration && (
                                    <span className="text-xs text-muted-foreground">
                                        {duration}
                                    </span>
                                )}
                                {result.notification_id && (
                                    appId ? (
                                        <Link
                                            to={`/apps/${appId}?tab=notifications${environmentQuery}`}
                                            className="inline-flex min-h-11 max-w-full items-center gap-1 font-mono text-xs text-primary hover:underline"
                                            title={`View notification ${result.notification_id}`}
                                        >
                                            <ExternalLink className="h-3 w-3" />
                                            notif: {result.notification_id.slice(0, 8)}…
                                        </Link>
                                    ) : (
                                        <span className="font-mono text-xs text-muted-foreground">
                                            notif: {result.notification_id.slice(0, 8)}…
                                        </span>
                                    )
                                )}
                                {result.digest_count != null && (
                                    <span className="text-xs text-muted-foreground">
                                        {result.digest_count > 0 ? `${result.digest_count} ${result.digest_count === 1 ? 'event' : 'events'} aggregated` : 'No aggregation recorded'}
                                    </span>
                                )}
                            </div>

                            {result.digest_execution_id && (
                                <p className="mt-1 text-xs text-muted-foreground whitespace-normal break-all">
                                    Delivery execution: <code>{result.digest_execution_id}</code>
                                </p>
                            )}

                            {result.error && (
                                <p className="mt-1 text-xs text-red-500 bg-red-50 dark:bg-red-950/30 px-2 py-1 rounded whitespace-normal break-words">
                                    {result.error}
                                </p>
                            )}
                        </div>
                    </div>
                );
            })}
        </div>
    );
};

export default ExecutionTimeline;
