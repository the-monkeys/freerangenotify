import { applyBranchTargets, referencesReceipt, referencesStep, type BranchTargets } from '../../lib/workflow-branches';
import { useWorkflowAccess } from './useWorkflowAccess';
import React, { useState, useEffect, useId } from 'react';
import { useParams, useNavigate, useSearchParams } from 'react-router-dom';
import { readDashboardScope, withDashboardScope } from '../../lib/dashboardScope';
import { workflowsAPI, applicationsAPI, topicsAPI } from '../../services/api';
import type { Workflow, WorkflowStep, WorkflowStatus, Application, Topic } from '../../types';
import { extractErrorMessage } from '../../lib/utils';
import WorkflowStepCard from '../../components/workflows/WorkflowStepCard';
import WorkflowStepEditor from '../../components/workflows/WorkflowStepEditor';
import UserSearchSelect from '../../components/UserSearchSelect';
import ResourcePicker from '../../components/ResourcePicker';
import JsonEditor from '../../components/JsonEditor';
import { SlidePanel } from '../../components/ui/slide-panel';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '../../components/ui/dialog';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Label } from '../../components/ui/label';
import { Textarea } from '../../components/ui/textarea';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/card';
import { ArrowLeft, Plus, ChevronDown, Loader2, Play, Save } from 'lucide-react';
import { toast } from 'sonner';

type BuilderStep = Omit<WorkflowStep, 'id'> & { id?: string };

const payloadHelp = 'Enter a JSON object such as {"product": "Book"} or leave this field blank.';

function parseTriggerPayload(value: string): Record<string, unknown> | undefined {
    if (!value.trim()) return {};
    try {
        const data = JSON.parse(value);
        if (data !== null && typeof data === 'object' && !Array.isArray(data)) return data;
    } catch {
        // Keep incomplete input editable while blocking the trigger.
    }
    return undefined;
}

function draftSnapshot(name: string, description: string, triggerId: string, steps: BuilderStep[]) {
    return JSON.stringify([name, description, triggerId, steps]);
}

const WorkflowBuilder: React.FC = () => {
    const formId = useId();
    const { id } = useParams<{ id: string }>();
    const navigate = useNavigate();
    const [params] = useSearchParams();
    const routeScope = readDashboardScope(params.get('scope'));
    const isEditMode = !!id;

    // App context
    const [apiKey, setApiKey] = useState<string | null>(
        params.has('scope') ? routeScope : localStorage.getItem('last_api_key')
    );
    const [selectedAppId, setSelectedAppId] = useState<string | null>(
        routeScope?.split(':')[1] || localStorage.getItem('last_app_id')
    );
    const {canWrite, loading: checkingAccess} = useWorkflowAccess(selectedAppId);

    // Form state
    const [name, setName] = useState('');
    const [description, setDescription] = useState('');
    const [triggerId, setTriggerId] = useState('');
    const [steps, setSteps] = useState<BuilderStep[]>([]);
    const [status, setStatus] = useState<WorkflowStatus>('draft');

    // Step editor
    const [showStepEditor, setShowStepEditor] = useState(false);
    const [editingStepIndex, setEditingStepIndex] = useState<number | null>(null);

    // Save / trigger state
    const [saving, setSaving] = useState(false);
    const [loadingWorkflow, setLoadingWorkflow] = useState(false);

    const [baseline, setBaseline] = useState(() => draftSnapshot('', '', '', []));
    const [discardOpen, setDiscardOpen] = useState(false);
    const confirmedNavigation = React.useRef(false);
    const leaveEditor = (href: string, replace = false) => {
        // The router checks blockers synchronously, before a new baseline can render.
        confirmedNavigation.current = true;
        try {
            navigate(withDashboardScope(href, apiKey), { replace });
        } finally {
            confirmedNavigation.current = false;
        }
    };
    const dirty = draftSnapshot(name, description, triggerId, steps) !== baseline;
    const testsBlocked = dirty || saving;

    useEffect(() => {
        if (!dirty) return;
        const guard = (event: Event) => {
            if (confirmedNavigation.current) return;
            event.preventDefault();
            if (event.type === 'beforeunload') (event as BeforeUnloadEvent).returnValue = '';
        };
        window.addEventListener('application:before-navigate', guard);
        window.addEventListener('beforeunload', guard);
        return () => {
            window.removeEventListener('application:before-navigate', guard);
            window.removeEventListener('beforeunload', guard);
        };
    }, [dirty]);

    // Test trigger state
    const [showTestTrigger, setShowTestTrigger] = useState(false);
    const [testUserId, setTestUserId] = useState<string | null>(null);
    const [testPayload, setTestPayload] = useState('{}');
    const [triggering, setTriggering] = useState(false);
    // Test trigger by topic state
    const [showTestByTopic, setShowTestByTopic] = useState(false);
    const [testTopicId, setTestTopicId] = useState<string | null>(null);
    const [testTopicPayload, setTestTopicPayload] = useState('{}');
    const [triggeringByTopic, setTriggeringByTopic] = useState(false);

    const userPayload = parseTriggerPayload(testPayload);
    const topicPayload = parseTriggerPayload(testTopicPayload);

    // Load existing workflow in edit mode
    useEffect(() => {
        if (canWrite && isEditMode && apiKey && id) {
            setLoadingWorkflow(true);
            workflowsAPI.get(apiKey, id)
                .then((w: Workflow) => {
                    setBaseline(draftSnapshot(w.name, w.description || '', w.trigger_id, w.steps));
                    setName(w.name);
                    setDescription(w.description || '');
                    setTriggerId(w.trigger_id);
                    setStatus(w.status);
                    setSteps(w.steps.map(step => ({ ...step })));
                })
                .catch(() => toast.error('Failed to load workflow'))
                .finally(() => setLoadingWorkflow(false));
        }
    }, [isEditMode, apiKey, id, canWrite]);

    const handleAppSelect = async (appId: string | null) => {
        if (!appId) return;
        try {
            const app = await applicationsAPI.get(appId);
            if (app) {
                setSelectedAppId(app.app_id);
                setApiKey(app.api_key);
                localStorage.setItem('last_app_id', app.app_id);
                localStorage.setItem('last_api_key', app.api_key);
            }
        } catch {
            toast.error('Failed to load application');
        }
    };

    // Step management
    const addStep = (step: BuilderStep, changes?: BranchTargets) => {
        const updated = [...steps, { ...step, order: steps.length + 1 }];
        setSteps(changes ? applyBranchTargets(updated, steps.length, changes) : updated);
        setShowStepEditor(false);
    };

    const updateStep = (index: number, step: BuilderStep, changes?: BranchTargets) => {
        const id = steps[index].id;
        if (id && steps[index].type === 'channel' && step.type !== 'channel' &&
            steps.some(other => referencesReceipt(other, id))) {
            toast.error('Change the unread condition before replacing this notification.');
            return;
        }
        const updated = steps.map((s, i) => i === index ? { ...s, ...step, order: i + 1 } : s);
        setSteps(changes ? applyBranchTargets(updated, index, changes) : updated);
        setEditingStepIndex(null);
        setShowStepEditor(false);
    };

    const removeStep = (index: number) => {
        const id = steps[index].id;
        if (id && steps.some((step, i) => i !== index && referencesStep(step, id))) {
            toast.error('Another step uses this step. Change that reference before removing it.');
            return;
        }
        setSteps(prev =>
            prev.filter((_, i) => i !== index).map((s, i) => ({ ...s, order: i + 1 }))
        );
    };

    // Save
    const handleSave = async (targetStatus?: WorkflowStatus) => {
        if (!canWrite) return;
        if (!apiKey) {
            toast.error('Select an application first');
            return;
        }
        if (!name.trim() || !triggerId.trim()) {
            toast.error('Name and Trigger ID are required');
            return;
        }
        if (steps.length === 0) {
            toast.error('Add at least one step');
            return;
        }

        setSaving(true);
        try {
            const payload = {
                name: name.trim(),
                description: description.trim(),
                steps,
                status: targetStatus || status,
            };

            if (isEditMode && id) {
                const saved = await workflowsAPI.update(apiKey, id, payload);
                setBaseline(draftSnapshot(saved.name, saved.description || '', saved.trigger_id, saved.steps));
                setName(saved.name);
                setDescription(saved.description || '');
                setTriggerId(saved.trigger_id);
                setSteps(saved.steps.map(step => ({ ...step })));
                if (targetStatus) setStatus(targetStatus);
                toast.success(`Workflow ${targetStatus === 'active' ? 'activated' : 'saved'}`);
            } else {
                const created = await workflowsAPI.create(apiKey, { ...payload, trigger_id: triggerId.trim() });
                toast.success('Workflow created');
                setBaseline(draftSnapshot(name, description, triggerId, steps));
                leaveEditor(`/workflows/${created.id}`, true);
            }
        } catch {
            toast.error('Failed to save workflow');
        } finally {
            setSaving(false);
        }
    };

    // Test trigger
    const handleTrigger = async () => {
        if (testsBlocked || !canWrite || !apiKey || !testUserId || !userPayload || triggering) return;
        setTriggering(true);
        try {
            await workflowsAPI.trigger(apiKey, {
                trigger_id: triggerId,
                user_id: testUserId,
                payload: userPayload,
            });
            toast.success('Workflow triggered successfully');
        } catch (err: any) {
            toast.error(extractErrorMessage(err, 'Failed to trigger workflow'));
        } finally {
            setTriggering(false);
        }
    };

    // Test trigger by topic
    const handleTriggerByTopic = async () => {
        if (testsBlocked || !canWrite || !apiKey || !testTopicId || !topicPayload || triggeringByTopic) return;
        setTriggeringByTopic(true);
        try {
            const result = await workflowsAPI.triggerByTopic(apiKey, {
                trigger_id: triggerId,
                topic_id: testTopicId,
                payload: topicPayload,
            });
            const rejected = result.rejected ?? 0;
            const unknown = result.unknown ?? 0;
            if (rejected || unknown) {
                const total = result.triggered + rejected + unknown;
                toast.warning(`Workflows started for ${result.triggered} of ${total} subscribers. ${rejected} rejected, ${unknown} unknown. Check workflow history before retrying.`);
            } else if (result.triggered === 0) {
                toast.warning('No subscribers reached. No workflows started.');
            } else {
                toast.success(`Workflow triggered for ${result.triggered} subscriber(s)`);
            }
        } catch (err: any) {
            toast.error(extractErrorMessage(err, 'Failed to trigger workflow by topic'));
        } finally {
            setTriggeringByTopic(false);
        }
    };

    if (!apiKey) {
        return (
            <div className="p-6 max-w-4xl mx-auto space-y-6">
                <h1 className="text-2xl font-semibold text-foreground">
                    {isEditMode ? 'Edit Workflow' : 'New Workflow'}
                </h1>
                <div className="max-w-xs">
                    <ResourcePicker<Application>
                        label="Application"
                        value={selectedAppId}
                        onChange={handleAppSelect}
                        fetcher={async () => applicationsAPI.list()}
                        labelKey="app_name"
                        valueKey="app_id"
                        placeholder="Select an application..."
                        hint="Select an app to create workflows for"
                    />
                </div>
            </div>
        );
    }

    if (!checkingAccess && !canWrite) {
        return (
            <div className="p-6 space-y-4">
                <p role="status">You need editing access to create or change workflows.</p>
                <Button onClick={() => navigate(withDashboardScope('/workflows', apiKey))}>Back to Workflows</Button>
            </div>
        );
    }

    if (checkingAccess || loadingWorkflow) {
        return (
            <div className="flex items-center justify-center h-64">
                <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
            </div>
        );
    }

    return (
        <fieldset disabled={saving} className="min-w-0 p-6 max-w-4xl mx-auto space-y-6">
            {/* Header */}
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-3">
                    <Button type="button" className="min-h-11" variant="ghost" size="sm" onClick={() => dirty ? setDiscardOpen(true) : leaveEditor('/workflows')}>
                        <ArrowLeft className="h-4 w-4 mr-1" />
                        Back
                    </Button>
                    <h1 className="text-xl font-semibold text-foreground">
                        {isEditMode ? 'Edit Workflow' : 'New Workflow'}
                    </h1>
                </div>
                <div className="flex items-center gap-2">
                    {status === 'active' ? (
                        <Button
                            type="button" className="min-h-11"
                            onClick={() => handleSave('active')}
                            disabled={saving}
                        >
                            {saving ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : <Save className="h-4 w-4 mr-2" />}
                            Save Changes
                        </Button>
                    ) : (
                        <>
                            <Button
                                type="button" className="min-h-11"
                                variant="outline"
                                onClick={() => handleSave()}
                                disabled={saving}
                            >
                                {saving ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : <Save className="h-4 w-4 mr-2" />}
                                Save Draft
                            </Button>
                            <Button
                                type="button" className="min-h-11"
                                onClick={() => handleSave('active')}
                                disabled={saving}
                            >
                                {saving ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : null}
                                Activate
                            </Button>
                        </>
                    )}
                </div>
            </div>

            <Dialog open={discardOpen} onOpenChange={setDiscardOpen}>
                <DialogContent className="max-w-md">
                    <DialogHeader>
                        <DialogTitle>Discard workflow changes?</DialogTitle>
                        <DialogDescription>Your changes have not been saved. Leaving will discard them.</DialogDescription>
                    </DialogHeader>
                    <div className="flex flex-col gap-2 sm:flex-row sm:justify-end">
                        <Button type="button" variant="outline" className="min-h-11" onClick={() => setDiscardOpen(false)}>Keep editing</Button>
                        <Button type="button" variant="destructive" className="min-h-11" onClick={() => leaveEditor('/workflows')}>Discard changes</Button>
                    </div>
                </DialogContent>
            </Dialog>

            {/* Basic Info */}
            <Card>
                <CardContent className="pt-6 space-y-4">
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                        <div className="space-y-2">
                            <Label htmlFor={`${formId}-name`}>Name <span className="text-destructive">*</span></Label>
                            <Input
                                id={`${formId}-name`} className="min-h-11" aria-required="true"
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                                placeholder="e.g., Welcome Onboarding Flow"
                            />
                        </div>
                        <div className="space-y-2">
                            <Label htmlFor={`${formId}-trigger`}>Trigger ID <span className="text-destructive">*</span></Label>
                            <Input
                                id={`${formId}-trigger`} aria-required="true"
                                readOnly={isEditMode}
                                aria-describedby={`${formId}-trigger-help`}
                                value={triggerId}
                                onChange={(e) => setTriggerId(e.target.value)}
                                placeholder="e.g., user_signup"
                                className="font-mono min-h-11"
                            />
                            <p id={`${formId}-trigger-help`} className="text-xs text-muted-foreground">
                                {isEditMode
                                    ? 'This ID stays the same so existing integrations keep working. Create a new workflow for a different ID.'
                                    : 'Choose a unique ID for your integration. You cannot change it after saving.'}
                            </p>
                        </div>
                    </div>
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-description`}>Description</Label>
                        <Textarea
                            id={`${formId}-description`}
                            value={description}
                            onChange={(e) => setDescription(e.target.value)}
                            placeholder="Describe what this workflow does..."
                            rows={2}
                        />
                    </div>
                </CardContent>
            </Card>

            {/* Steps */}
            <div>
                <div className="flex items-center justify-between mb-4">
                    <h2 className="text-lg font-medium text-foreground">Steps</h2>
                    <span className="text-sm text-muted-foreground">{steps.length} step{steps.length !== 1 ? 's' : ''}</span>
                </div>

                {steps.length === 0 && (
                    <div className="border-2 border-dashed border-border rounded-lg p-8 text-center">
                        <p className="text-sm text-muted-foreground mb-3">
                            No steps yet. Add your first step to define the notification flow.
                        </p>
                        <Button
                            type="button" className="min-h-11"
                            variant="outline"
                            onClick={() => {
                                setEditingStepIndex(null);
                                setShowStepEditor(true);
                            }}
                        >
                            <Plus className="h-4 w-4 mr-2" />
                            Add First Step
                        </Button>
                    </div>
                )}

                {steps.length > 0 && (
                    <div className="space-y-0">
                        {steps.map((step, index) => (
                            <React.Fragment key={index}>
                                <WorkflowStepCard
                                    previous={steps.slice(0, index)}
                                    step={{ ...step, id: step.id || `step-${index}` }}
                                    index={index}
                                    onEdit={() => {
                                        setEditingStepIndex(index);
                                        setShowStepEditor(true);
                                    }}
                                    onRemove={() => removeStep(index)}
                                />
                                {/* Connector */}
                                {index < steps.length - 1 && (
                                    <div className="flex flex-col items-center py-1">
                                        <div className="w-px h-4 bg-border" />
                                        <ChevronDown className="h-3.5 w-3.5 text-muted-foreground -mt-0.5" />
                                    </div>
                                )}
                            </React.Fragment>
                        ))}

                        {/* Add step button */}
                        <div className="flex flex-col items-center pt-2">
                            <div className="w-px h-4 bg-border" />
                            <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                className="mt-1 min-h-11"
                                onClick={() => {
                                    setEditingStepIndex(null);
                                    setShowStepEditor(true);
                                }}
                            >
                                <Plus className="h-3.5 w-3.5 mr-1.5" />
                                Add Step
                            </Button>
                        </div>
                    </div>
                )}
            </div>

            {isEditMode && status === 'active' && dirty && (
                <p role="status" className="text-sm text-muted-foreground">
                    Save or undo your changes before testing this workflow.
                </p>
            )}

            {/* Test Trigger (collapsible) */}
            {isEditMode && status === 'active' && (
                <Card>
                    <CardHeader>
                        <CardTitle>
                            <button
                                type="button"
                                disabled={testsBlocked}
                                aria-expanded={showTestTrigger}
                                onClick={() => setShowTestTrigger(value => !value)}
                                className="flex min-h-11 w-full cursor-pointer items-center gap-2 rounded-md text-left text-base focus-visible:outline-2 focus-visible:outline-ring"
                            >
                                <Play className="h-4 w-4" />
                                Test Trigger
                                <ChevronDown className={`h-4 w-4 ml-auto transition-transform ${showTestTrigger ? 'rotate-180' : ''}`} />
                            </button>
                        </CardTitle>
                    </CardHeader>
                    {showTestTrigger && (
                        <CardContent className="space-y-4 pt-0">
                            <div className="space-y-1.5">
                                <Label htmlFor={`${formId}-subscriber`}>User *</Label>
                                <UserSearchSelect
                                    id={`${formId}-subscriber`}
                                    hintId={`${formId}-subscriber-help`}
                                    apiKey={apiKey}
                                    value={testUserId || ''}
                                    onChange={setTestUserId}
                                    placeholder="Search users..."
                                    required
                                />
                                <p id={`${formId}-subscriber-help`} className="text-xs text-muted-foreground">
                                    Select the user who will receive this test notification.
                                </p>
                            </div>
                            <JsonEditor
                                label="Payload"
                                value={testPayload}
                                validationError={userPayload ? null : payloadHelp}
                                onChange={setTestPayload}
                                hint={'Variables for your template, e.g. {"user_name": "Alice"}'}
                                rows={4}
                            />
                            <Button
                                type="button" className="min-h-11"
                                onClick={handleTrigger}
                                disabled={testsBlocked || !testUserId || !userPayload || triggering}
                            >
                                {triggering && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
                                Trigger Workflow
                            </Button>
                        </CardContent>
                    )}
                </Card>
            )}

            {/* Test Trigger by Topic (collapsible) */}
            {isEditMode && status === 'active' && (
                <Card>
                    <CardHeader>
                        <CardTitle>
                            <button
                                type="button"
                                disabled={testsBlocked}
                                aria-expanded={showTestByTopic}
                                onClick={() => setShowTestByTopic(value => !value)}
                                className="flex min-h-11 w-full cursor-pointer items-center gap-2 rounded-md text-left text-base focus-visible:outline-2 focus-visible:outline-ring"
                            >
                                <Play className="h-4 w-4" />
                                Test Trigger by Topic
                                <ChevronDown className={`h-4 w-4 ml-auto transition-transform ${showTestByTopic ? 'rotate-180' : ''}`} />
                            </button>
                        </CardTitle>
                    </CardHeader>
                    {showTestByTopic && (
                        <CardContent className="space-y-4 pt-0">
                            <ResourcePicker<Topic>
                                label="Topic"
                                value={testTopicId}
                                onChange={setTestTopicId}
                                fetcher={async () => {
                                    const res = await topicsAPI.list(apiKey!, 100, 0, { ownedOnly: true });
                                    return res.topics || [];
                                }}
                                labelKey="name"
                                valueKey="id"
                                hint="Select a topic - workflow will run for all subscribers"
                                placeholder="Search topics..."
                                required
                            />
                            <JsonEditor
                                label="Payload"
                                value={testTopicPayload}
                                validationError={topicPayload ? null : payloadHelp}
                                onChange={setTestTopicPayload}
                                hint={'Variables for your templates, e.g. {"product": "v2"}'}
                                rows={4}
                            />
                            <Button
                                type="button" className="h-auto min-h-11 w-full whitespace-normal py-2 sm:w-auto"
                                onClick={handleTriggerByTopic}
                                disabled={testsBlocked || !testTopicId || !topicPayload || triggeringByTopic}
                            >
                                {triggeringByTopic && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
                                Trigger for Topic Subscribers
                            </Button>
                        </CardContent>
                    )}
                </Card>
            )}

            {/* Step Editor Panel */}
            <SlidePanel
                open={showStepEditor}
                onClose={() => {
                    setShowStepEditor(false);
                    setEditingStepIndex(null);
                }}
                title={editingStepIndex !== null ? `Edit Step ${editingStepIndex + 1}` : 'Add Step'}
            >
                {showStepEditor && (
                    <WorkflowStepEditor
                        key={editingStepIndex !== null ? `edit-${editingStepIndex}` : 'new'}
                        step={editingStepIndex !== null ? steps[editingStepIndex] : null}
                        apiKey={apiKey!}
                        previous={steps.slice(0, editingStepIndex ?? steps.length)}
                        following={editingStepIndex === null ? [] : steps.slice(editingStepIndex + 1)}
                        onSave={(step, changes) => {
                            if (editingStepIndex !== null) {
                                updateStep(editingStepIndex, step, changes);
                            } else {
                                addStep(step, changes);
                            }
                        }}
                        onCancel={() => {
                            setShowStepEditor(false);
                            setEditingStepIndex(null);
                        }}
                    />
                )}
            </SlidePanel>
        </fieldset>
    );
};

export default WorkflowBuilder;
