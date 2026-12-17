import React from 'react';
import type { WorkflowStep } from '../../types';
import { Button } from '../ui/button';
import { Send, Clock, Layers, GitBranch, Pencil, X } from 'lucide-react';

const stepMeta: Record<string, { icon: React.ReactNode; color: string; label: string }> = {
    channel: { icon: <Send className="h-4 w-4" />, color: 'border-l-blue-500', label: 'Channel' },
    delay: { icon: <Clock className="h-4 w-4" />, color: 'border-l-amber-500', label: 'Delay' },
    digest: { icon: <Layers className="h-4 w-4" />, color: 'border-l-purple-500', label: 'Digest' },
    condition: { icon: <GitBranch className="h-4 w-4" />, color: 'border-l-green-500', label: 'Condition' },
};

type EarlierStep = Pick<WorkflowStep, 'type' | 'name'> & { id?: string };

function getStepSummary(step: WorkflowStep, previous: EarlierStep[]): string {
    const c = step.config;
    switch (step.type) {
        case 'channel':
            return `Channel: ${c.channel || '—'}, Template: ${c.template_id ? c.template_id.slice(0, 12) + '...' : 'none'}`;
        case 'delay':
            return `Wait: ${c.duration || '—'}`;
        case 'digest':
            return `Key: ${c.digest_key || '—'}, Window: ${c.window || '—'}`;
        case 'condition':
            if (c.condition?.operator === 'not_read') {
                const source = previous.findIndex(item =>
                    item.type === 'channel' && item.id && item.id === c.condition?.field);
                if (source < 0) return 'Check the earlier notification for this unread condition.';
                const name = previous[source].name;
                return `If the notification from step ${source + 1}${name ? ' (' + name + ')' : ''} is unread`;
            }
            return c.condition
                ? `IF ${c.condition.field} ${c.condition.operator} ${JSON.stringify(c.condition.value)}`
                : 'No condition configured';
        default:
            return '';
    }
}

interface WorkflowStepCardProps {
    step: WorkflowStep;
    index: number;
    previous: EarlierStep[];
    onEdit: () => void;
    onRemove: () => void;
}

const WorkflowStepCard: React.FC<WorkflowStepCardProps> = ({
    step,
    index,
    previous,
    onEdit,
    onRemove,
}) => {
    const meta = stepMeta[step.type] || stepMeta.channel;

    return (
        <div className={`group border border-border rounded-lg ${meta.color} border-l-[3px] bg-card`}>
            <div className="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
                <div className="flex items-center gap-3 min-w-0">
                    <span className="text-muted-foreground">{meta.icon}</span>
                    <div className="min-w-0">
                        <p className="text-sm font-medium text-foreground break-words">
                            Step {index + 1}: {step.name || meta.label}
                        </p>
                        <p className="text-xs text-muted-foreground break-words">
                            {getStepSummary(step, previous)}
                        </p>
                    </div>
                </div>
                <div className="flex shrink-0 items-center justify-end gap-1">
                    <Button variant="ghost" size="sm" type="button" aria-label={`Edit step ${index + 1}`} onClick={onEdit} className="h-11 w-11 p-0">
                        <Pencil className="h-3.5 w-3.5" />
                    </Button>
                    <Button variant="ghost" size="sm" type="button" aria-label={`Remove step ${index + 1}`} onClick={onRemove} className="h-11 w-11 p-0">
                        <X className="h-3.5 w-3.5" />
                    </Button>
                </div>
            </div>
        </div>
    );
};

export default WorkflowStepCard;
