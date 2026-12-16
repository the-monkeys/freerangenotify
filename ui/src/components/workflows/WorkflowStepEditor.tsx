import type { BranchTargets } from '../../lib/workflow-branches';
import React, { useState, useEffect, useId } from 'react';
import type { WorkflowStep, WorkflowStepType, StepConfig, StepCondition, Template } from '../../types';
import { templatesAPI } from '../../services/api';
import ResourcePicker from '../ResourcePicker';
import { isValidWorkflowDelay, isValidWorkflowDigest } from '../../lib/workflow-digest';
import { Button } from '../ui/button';
import { Input } from '../ui/input';
import { Label } from '../ui/label';
import { Badge } from '../ui/badge';
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from '../ui/select';

const STEP_TYPES: { value: WorkflowStepType; label: string; description: string }[] = [
    { value: 'channel', label: 'Channel', description: 'Send via a delivery channel' },
    { value: 'delay', label: 'Delay', description: 'Wait before continuing' },
    { value: 'digest', label: 'Digest', description: 'Batch events together' },
    { value: 'condition', label: 'Condition', description: 'Branch on a condition' },
];

const CHANNELS = [
    'email', 'push', 'sms', 'webhook', 'sse',
    'slack', 'discord', 'whatsapp',
];

const OPERATORS: { value: string; label: string }[] = [
    { value: 'eq', label: 'equals' },
    { value: 'neq', label: 'not equals' },
    { value: 'contains', label: 'contains' },
    { value: 'gt', label: 'greater than' },
    { value: 'lt', label: 'less than' },
    { value: 'exists', label: 'exists' },
    { value: 'not_read', label: 'not read' },
];

interface WorkflowStepEditorProps {
    step: Partial<WorkflowStep> | null;
    apiKey: string;
    previous?: (Pick<WorkflowStep, 'type' | 'name' | 'order'> & { id?: string })[];
    following?: { id?: string; name: string; order: number }[];
    onSave: (step: Omit<WorkflowStep, 'id'>, changes?: BranchTargets) => void;
    onCancel: () => void;
}

const WorkflowStepEditor: React.FC<WorkflowStepEditorProps> = ({
    step,
    previous = [],
    following = [],
    apiKey,
    onSave,
    onCancel,
}) => {
    const formId = useId();
    const [type, setType] = useState<WorkflowStepType>(step?.type || 'channel');
    const [name, setName] = useState(step?.name || '');
    const [config, setConfig] = useState<StepConfig>(step?.config || {});
    const [skipIf, setSkipIf] = useState<StepCondition | undefined>(step?.skip_if);

    const [routes, setRoutes] = useState<BranchTargets>({});

    const unread = config.condition?.operator === 'not_read';
    const sends = previous.filter(item => item.type === 'channel');
    const stored = unread && config.condition?.field;
    const selectedOrder = routes.readFrom ?? (stored ? sends.find(item => item.id === stored)?.order : undefined);
    const selected = sends.find(item => item.order === selectedOrder);

    // Reset config when type changes (but not on initial mount)
    const [initialized, setInitialized] = useState(false);
    useEffect(() => {
        if (initialized) {
            setConfig({});
            setSkipIf(undefined);
            setRoutes({});
        }
        setInitialized(true);
    }, [type]);

    const delayValid = type === 'delay' && isValidWorkflowDelay(
        config.duration || '', step?.type === 'delay' ? step.config?.duration : undefined,
    );
    const isValid = (): boolean => {
        if (!name.trim() && !type) return false;
        switch (type) {
            case 'channel':
                return !!config.channel && !!config.template_id;
            case 'delay':
                return delayValid;
            case 'digest':
                return isValidWorkflowDigest(config);
            case 'condition':
                if (unread) return !!selected || !!stored;
                return !!config.condition?.field && !!config.condition?.operator;
            default:
                return true;
        }
    };

    const handleSave = () => {
        if (!isValid()) return;
        const stepName = name.trim() || STEP_TYPES.find(t => t.value === type)?.label || 'Step';
        onSave({
            name: stepName,
            type,
            order: step?.order ?? 0,
            config,
            skip_if: skipIf,
        }, type === 'condition' ? routes : undefined);
    };

    return (
        <div className="space-y-6 p-1">
            {/* Step Type */}
            <div className="space-y-2">
                <Label htmlFor={`${formId}-type`}>Step Type</Label>
                <Select value={type} onValueChange={(v) => setType(v as WorkflowStepType)}>
                    <SelectTrigger id={`${formId}-type`} className="w-full min-h-11">
                        <SelectValue placeholder="Select step type" />
                    </SelectTrigger>
                    <SelectContent>
                        {STEP_TYPES.map(st => (
                            <SelectItem key={st.value} value={st.value} className="min-h-11">
                                {st.label}: {st.description}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
            </div>

            {/* Name */}
            <div className="space-y-2">
                <Label htmlFor={`${formId}-name`}>Step Name</Label>
                <Input
                    id={`${formId}-name`} className="min-h-11"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder={`e.g., Send welcome email`}
                />
                <p className="text-xs text-muted-foreground">
                    A descriptive name for this step
                </p>
            </div>

            {/* ── Channel Config ── */}
            {type === 'channel' && (
                <div className="space-y-4">
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-channel`}>Channel <span className="text-destructive">*</span></Label>
                        <Select
                            value={config.channel || ''}
                            onValueChange={(v) => setConfig({ ...config, channel: v, template_id: '' })}
                        >
                            <SelectTrigger id={`${formId}-channel`} className="w-full min-h-11" aria-required="true">
                                <SelectValue placeholder="Select channel" />
                            </SelectTrigger>
                            <SelectContent>
                                {CHANNELS.map(ch => (
                                    <SelectItem key={ch} value={ch} className="min-h-11">{ch}</SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </div>

                    {config.channel && (
                        <ResourcePicker<Template>
                            key={`tpl-${config.channel}`}
                            label="Template"
                            value={config.template_id || null}
                            onChange={(id) => setConfig({ ...config, template_id: id || '' })}
                            fetcher={async () => {
                                const res = await templatesAPI.list(apiKey, 100, 0);
                                return (res.templates || []).filter(
                                    (t: Template) => !config.channel || t.channel === config.channel
                                );
                            }}
                            labelKey="name"
                            valueKey="id"
                            renderItem={(t: Template) => (
                                <div className="flex items-center justify-between w-full">
                                    <span>{t.name}</span>
                                    <Badge variant="outline" className="text-xs">{t.channel}</Badge>
                                </div>
                            )}
                            hint="Select the template for this notification. Only templates matching the selected channel are shown."
                            placeholder="Search templates..."
                            required
                        />
                    )}

                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-provider`}>Provider (optional)</Label>
                        <Input
                            id={`${formId}-provider`} className="min-h-11"
                            value={config.provider || ''}
                            onChange={(e) => setConfig({ ...config, provider: e.target.value })}
                            placeholder="e.g., sendgrid, custom-smtp"
                        />
                        <p className="text-xs text-muted-foreground">
                            Override the default provider for this channel
                        </p>
                    </div>
                </div>
            )}

            {/* ── Delay Config ── */}
            {type === 'delay' && (
                <div className="space-y-2">
                    <Label htmlFor={`${formId}-duration`}>Duration <span className="text-destructive">*</span></Label>
                    <Input
                        id={`${formId}-duration`} className="min-h-11" aria-required="true"
                        value={config.duration || ''}
                        onChange={(e) => setConfig({ ...config, duration: e.target.value })}
                        aria-describedby={`${formId}-duration-help`}
                        aria-invalid={!!config.duration && !delayValid}
                        placeholder="e.g., 30m, 1h30m, 24h"
                    />
                    <p id={`${formId}-duration-help`} className="text-xs text-muted-foreground">
                        {config.duration && !delayValid && <span role="alert" className="text-destructive">Enter a positive wait time. </span>}
                        Use 30m for half an hour, 1h30m for 90 minutes or 168h for one week.
                    </p>
                </div>
            )}

            {/* ── Digest Config ── */}
            {type === 'digest' && (
                <div className="space-y-4">
                    <p className="text-xs text-muted-foreground">
                        Cancel before collection to exclude an event. Later cancellation does not remove an event from the collected batch.
                    </p>
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-digest-key`}>Digest Key <span className="text-destructive">*</span></Label>
                        <Input
                            id={`${formId}-digest-key`} className="min-h-11" aria-required="true"
                            value={config.digest_key || ''}
                            onChange={(e) => setConfig({ ...config, digest_key: e.target.value })}
                            placeholder="e.g., user_activities"
                        />
                        <p className="text-xs text-muted-foreground">
                            Events for the same subscriber and key are grouped. If a payload field has this name, different values form separate groups.
                        </p>
                    </div>
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-window`}>Window <span className="text-destructive">*</span></Label>
                        <Input
                            id={`${formId}-window`} className="min-h-11" aria-required="true"
                            value={config.window || ''}
                            onChange={(e) => setConfig({ ...config, window: e.target.value })}
                            placeholder="e.g., 1h, 30m"
                        />
                        <p className="text-xs text-muted-foreground">
                            Use a positive duration, such as 30s or 1h30m. Add a following channel step to deliver the summary.
                        </p>
                    </div>
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-max-batch`}>Max Batch</Label>
                        <Input
                            id={`${formId}-max-batch`} className="min-h-11"
                            type="number" min="0" step="1"
                            value={config.max_batch ?? ''}
                            onChange={(e) => setConfig({ ...config, max_batch: e.target.value === '' ? 0 : Number(e.target.value) })}
                            placeholder="0 = unlimited"
                        />
                        <p className="text-xs text-muted-foreground">
                            Maximum events in each summary. 0 means unlimited; extra events form another summary.
                        </p>
                    </div>
                </div>
            )}

            {/* ── Condition Config ── */}
            {type === 'condition' && (
                <div className="space-y-4">
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-operator`}>Operator <span className="text-destructive">*</span></Label>
                        <Select
                            value={config.condition?.operator || 'eq'}
                            onValueChange={v => {
                                const reset = unread !== (v === 'not_read');
                                if (reset) setRoutes(prev => ({ ...prev, readFrom: undefined }));
                                setConfig({
                                    ...config,
                                    condition: {
                                        ...config.condition,
                                        field: reset ? '' : config.condition?.field || '',
                                        operator: v as StepCondition['operator'],
                                        value: reset ? '' : config.condition?.value ?? '',
                                    },
                                });
                            }}
                        >
                            <SelectTrigger id={`${formId}-operator`} className="w-full min-h-11" aria-required="true">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                {OPERATORS.map(op => (
                                    <SelectItem key={op.value} value={op.value} className="min-h-11">{op.label}</SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </div>
                    {unread ? (
                        <div className="space-y-2">
                            <Label htmlFor={`${formId}-receipt`}>Earlier notification *</Label>
                            <Select value={selected ? String(selected.order) : ''} disabled={!sends.length}
                                onValueChange={v => setRoutes(prev => ({ ...prev, readFrom: Number(v) }))}>
                                <SelectTrigger id={`${formId}-receipt`} className="w-full min-h-11 min-w-0" aria-required="true">
                                    <SelectValue placeholder={stored ? 'Keep existing reference' : 'Choose a notification'}>
                                        {selected && `Step ${selected.order} · ${selected.name}`}
                                    </SelectValue>
                                </SelectTrigger>
                                <SelectContent>
                                    {sends.map(item => (
                                        <SelectItem className="min-h-11" key={item.order} value={String(item.order)}>
                                            Step {item.order} · {item.name}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                            <p className="text-sm text-muted-foreground">
                                {stored && !selected ? 'The existing reference could not be matched. It will be kept unless you choose another notification.'
                                    : sends.length ? 'If the recipient has not read this notification, the workflow follows the true branch.'
                                    : 'Add a channel step before using this condition.'}
                            </p>
                        </div>
                    ) : (
                        <>
                            <div className="space-y-2">
                                <Label htmlFor={`${formId}-field`}>Field <span className="text-destructive">*</span></Label>
                                <Input
                                    id={`${formId}-field`} className="min-h-11" aria-required="true"
                                    value={config.condition?.field || ''}
                                    onChange={(e) => setConfig({
                                        ...config,
                                        condition: {
                                            ...config.condition,
                                            field: e.target.value,
                                            operator: config.condition?.operator || 'eq',
                                            value: config.condition?.value ?? '',
                                        },
                                    })}
                                    placeholder="e.g., payload.opened"
                                />
                                <p className="text-xs text-muted-foreground">
                                    JSON path in the payload to evaluate
                                </p>
                            </div>
                            <div className="space-y-2">
                                <Label htmlFor={`${formId}-value`}>Value</Label>
                                <Input
                                    id={`${formId}-value`} className="min-h-11"
                                    value={config.condition?.value?.toString() || ''}
                                    onChange={(e) => setConfig({
                                        ...config,
                                        condition: {
                                            ...config.condition,
                                            field: config.condition?.field || '',
                                            operator: config.condition?.operator || 'eq',
                                            value: e.target.value,
                                        },
                                    })}
                                    placeholder="e.g., true, 5, opened"
                                />
                                <p className="text-xs text-muted-foreground">
                                    The value to compare against. Not required for &apos;exists&apos;.
                                </p>
                            </div>
                        </>
                    )}
                    {(['on_success', 'on_failure'] as const).map(key => {
                        const saved = step?.[key];
                        const current = saved ? following.find(item => item.id === saved)?.order : 0;
                        const value = routes[key] ?? current;
                        const target = following.find(item => item.order === value);
                        const label = target ? `Step ${target.order} · ${target.name}`
                            : value === undefined ? 'Keep existing route' : 'End workflow';
                        return (
                            <div className="space-y-2" key={key}>
                                <Label htmlFor={`${formId}-${key}`}>{key === 'on_success' ? 'If true' : 'If false'}</Label>
                                <Select value={value === undefined ? 'retained' : String(value)}
                                    onValueChange={v => setRoutes(prev => ({ ...prev, [key]: v === 'retained' ? undefined : Number(v) }))}>
                                    <SelectTrigger id={`${formId}-${key}`} className="w-full min-h-11 min-w-0">
                                        <SelectValue className="truncate">{label}</SelectValue>
                                    </SelectTrigger>
                                    <SelectContent>
                                        {current === undefined && <SelectItem value="retained">Keep existing route</SelectItem>}
                                        <SelectItem className="min-h-11" value="0">End workflow</SelectItem>
                                        {following.map(item => (
                                            <SelectItem className="min-h-11" key={item.order} value={String(item.order)}>
                                                Step {item.order} · {item.name}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                        );
                    })}
                    {!following.length && <p className="text-sm text-muted-foreground">
                        Add the next steps, then edit this condition to choose where each outcome goes.
                    </p>}
                </div>
            )}

            {/* Footer */}
            <div className="flex justify-end gap-3 pt-4 border-t border-border">
                <Button type="button" className="min-h-11" variant="outline" onClick={onCancel}>
                    Cancel
                </Button>
                <Button type="button" className="min-h-11" onClick={handleSave} disabled={!isValid()}>
                    {step?.name ? 'Update Step' : 'Add Step'}
                </Button>
            </div>
        </div>
    );
};

export default WorkflowStepEditor;
