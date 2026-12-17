import { loadWorkflowCatalog } from '../../lib/workflowCatalog';
import { localWorkflows } from '../../lib/dashboardScope';
import { useWorkflowAccess } from '../workflows/useWorkflowAccess';
import React, { useState, useCallback, useId } from 'react';
import { topicsAPI, applicationsAPI } from '../../services/api';
import type { Topic, TopicSubscription, CreateTopicRequest, UpdateTopicRequest, Application, Workflow } from '../../types';
import { useApiQuery } from '../../hooks/use-api-query';
import UserSearchSelect from '../../components/UserSearchSelect';
import ResourcePicker from '../../components/ResourcePicker';
import SkeletonTable from '../../components/SkeletonTable';
import EmptyState from '../../components/EmptyState';
import ConfirmDialog from '../../components/ConfirmDialog';
import { Pagination } from '../../components/Pagination';
import { SlidePanel } from '../../components/ui/slide-panel';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Label } from '../../components/ui/label';
import { Textarea } from '../../components/ui/textarea';
import { Badge } from '../../components/ui/badge';
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from '../../components/ui/table';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '../../components/ui/dropdown-menu';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../components/ui/select';
import { Tag, Plus, MoreHorizontal, Pencil, Trash2, Users, Loader2, X } from 'lucide-react';
import { timeAgo } from '../../lib/utils';
import { toast } from 'sonner';

interface TopicsListProps {
    apiKey?: string;
    embedded?: boolean;
    canWrite?: boolean;
}

const PAGE_SIZE = 15;

const TopicsList: React.FC<TopicsListProps> = ({ apiKey: propApiKey, embedded, canWrite: embeddedCanWrite }) => {
    const formId = useId();
    const [ownApiKey, setOwnApiKey] = useState<string | null>(
        propApiKey || localStorage.getItem('last_api_key')
    );
    const [selectedAppId, setSelectedAppId] = useState<string | null>(
        localStorage.getItem('last_app_id')
    );
    const apiKey = propApiKey || ownApiKey;
    const { canWrite: standaloneCanWrite } = useWorkflowAccess(embedded ? null : selectedAppId);
    const canWrite = embedded ? embeddedCanWrite === true : standaloneCanWrite;

    const [page, setPage] = useState(1);
    const offset = (page - 1) * PAGE_SIZE;

    const { data, loading, refetch } = useApiQuery(
        () => topicsAPI.list(apiKey!, PAGE_SIZE, offset),
        [apiKey, offset],
        { 
            enabled: !!apiKey,
            cacheKey: `topics-list-${apiKey}-${offset}`
        }

    );

    const { data: workflowsData } = useApiQuery(
        () => loadWorkflowCatalog(apiKey!),
        [apiKey],
        { enabled: !!apiKey }
    );
    const workflows: Workflow[] = localWorkflows(workflowsData?.workflows, apiKey, selectedAppId);

    // Topic editor state
    const [showEditor, setShowEditor] = useState(false);
    const [editingTopic, setEditingTopic] = useState<Topic | null>(null);
    const [saving, setSaving] = useState(false);
    const [formName, setFormName] = useState('');
    const [formKey, setFormKey] = useState('');
    const [formDesc, setFormDesc] = useState('');
    const [formOnSubscribeTriggerId, setFormOnSubscribeTriggerId] = useState('');

    // Subscribers panel state
    const [subscriberTopic, setSubscriberTopic] = useState<Topic | null>(null);
    const [subscribers, setSubscribers] = useState<TopicSubscription[]>([]);
    const [loadingSubs, setLoadingSubs] = useState(false);
    const [addUserId, setAddUserId] = useState<string | null>(null);
    const [addingSub, setAddingSub] = useState(false);

    const subscriberRequest = React.useRef(0);
    const [memberPage, setMemberPage] = useState(1);
    const [memberTotal, setMemberTotal] = useState(0);
    const [memberError, setMemberError] = useState(false);

    const closeSubscribers = () => {
        subscriberRequest.current++;
        setSubscriberTopic(null);
        setSubscribers([]);
        setAddUserId(null);
        setLoadingSubs(false);
        setAddingSub(false);
    };

    // Delete
    const [deleteTarget, setDeleteTarget] = useState<Topic | null>(null);

    const handleAppSelect = async (appId: string | null) => {
        if (!appId) return;
        try {
            const app = await applicationsAPI.get(appId);
            if (app) {
                closeSubscribers();
                setSelectedAppId(app.app_id);
                setOwnApiKey(app.api_key);
                localStorage.setItem('last_app_id', app.app_id);
                localStorage.setItem('last_api_key', app.api_key);
            }
        } catch {
            toast.error('Failed to load application');
        }
    };

    const openCreate = () => {
        setEditingTopic(null);
        setFormName('');
        setFormKey('');
        setFormDesc('');
        setFormOnSubscribeTriggerId('');
        setShowEditor(true);
    };

    const openEdit = (topic: Topic) => {
        setEditingTopic(topic);
        setFormName(topic.name);
        setFormKey(topic.key);
        setFormDesc(topic.description || '');
        setFormOnSubscribeTriggerId(topic.on_subscribe_trigger_id || '');
        setShowEditor(true);
    };

    const handleSave = async () => {
        if (!canWrite) return;
        if (!apiKey || !formName.trim() || !formKey.trim()) {
            toast.error('Name and Key are required');
            return;
        }
        setSaving(true);
        try {
            if (editingTopic) {
                const updatePayload: UpdateTopicRequest = {
                    name: formName.trim(),
                    key: formKey.trim(),
                    description: formDesc.trim() || undefined,
                    on_subscribe_trigger_id: formOnSubscribeTriggerId,
                };
                await topicsAPI.update(apiKey, editingTopic.id, updatePayload);
                toast.success('Topic updated');
            } else {
                const payload: CreateTopicRequest = {
                    name: formName.trim(),
                    key: formKey.trim(),
                    description: formDesc.trim() || undefined,
                    on_subscribe_trigger_id: formOnSubscribeTriggerId || undefined,
                };
                await topicsAPI.create(apiKey, payload);
                toast.success('Topic created');
            }
            setShowEditor(false);
            refetch();
        } catch {
            toast.error('Failed to save topic');
        } finally {
            setSaving(false);
        }
    };

    const handleDelete = async () => {
        if (!canWrite || !apiKey || !deleteTarget) return;
        try {
            await topicsAPI.delete(apiKey, deleteTarget.id);
            toast.success('Topic deleted');
            setDeleteTarget(null);
            refetch();
        } catch {
            toast.error('Failed to delete topic');
        }
    };

    // Subscribers
    const loadSubscribers = useCallback(async (topic: Topic, page = 1) => {
        if (!apiKey) return;
        const request = ++subscriberRequest.current;
        setSubscriberTopic(topic);
        setAddingSub(false);
        setAddUserId(null);
        setSubscribers([]);
        setMemberError(false);
        setMemberPage(page);
        setMemberTotal(0);
        setLoadingSubs(true);
        try {
            const fetchPage = (number: number) =>
                topicsAPI.getSubscribers(apiKey, topic.id, PAGE_SIZE, (number - 1) * PAGE_SIZE);
            let result = await fetchPage(page);
            if (subscriberRequest.current !== request) return;
            // Removing the final member of the last page may shrink the list.
            const last = Math.max(1, Math.ceil(result.total / PAGE_SIZE));
            if (page > last) {
                result = await fetchPage(last);
                if (subscriberRequest.current !== request) return;
                setMemberPage(last);
            }
            setSubscribers(result.subscribers || []);
            setMemberTotal(result.total);
        } catch {
            if (subscriberRequest.current === request) setMemberError(true);
        } finally {
            if (subscriberRequest.current === request) setLoadingSubs(false);
        }
    }, [apiKey]);

    const handleAddSubscriber = async () => {
        if (!canWrite || !apiKey || !subscriberTopic || !addUserId) return;
        const request = subscriberRequest.current;
        setAddingSub(true);
        try {
            const result = await topicsAPI.addSubscribers(apiKey, subscriberTopic.id, { user_ids: [addUserId] });
            toast.success(result?.added === 0 ? 'Already subscribed to this topic' : 'Subscriber added');
            if (subscriberRequest.current === request) loadSubscribers(subscriberTopic);
            refetch(); // update subscriber_count
        } catch {
            toast.error('Failed to add subscriber');
        } finally {
            if (subscriberRequest.current === request) setAddingSub(false);
        }
    };

    const handleRemoveSubscriber = async (userId: string) => {
        if (!canWrite || !apiKey || !subscriberTopic) return;
        const request = subscriberRequest.current;
        try {
            await topicsAPI.removeSubscribers(apiKey, subscriberTopic.id, { user_ids: [userId] });
            toast.success('Subscriber removed');
            if (subscriberRequest.current === request) loadSubscribers(subscriberTopic, memberPage);
            refetch();
        } catch {
            toast.error('Failed to remove subscriber');
        }
    };

    const topics: Topic[] = data?.topics || [];
    const total: number = data?.total || 0;

    if (!apiKey && !embedded) {
        return (
            <div className="p-6 max-w-6xl mx-auto space-y-6">
                <h1 className="text-2xl font-semibold text-foreground">Topics</h1>
                <div className="max-w-xs">
                    <ResourcePicker<Application>
                        label="Application"
                        value={selectedAppId}
                        onChange={handleAppSelect}
                        fetcher={async () => applicationsAPI.list()}
                        labelKey="app_name"
                        valueKey="app_id"
                        placeholder="Select an application..."
                    />
                </div>
            </div>
        );
    }

    return (
        <div className={embedded ? 'space-y-4' : 'p-6 max-w-6xl mx-auto space-y-6'}>
            {/* Header */}
            {!embedded && (
                <div className="space-y-4">
                    <div className="flex items-center justify-between">
                        <div className="flex items-center gap-3">
                            <Tag className="h-5 w-5 text-muted-foreground" />
                            <h1 className="text-2xl font-semibold text-foreground">Topics</h1>
                        </div>
                        {canWrite && (<Button className="min-h-11" onClick={openCreate}>
                            <Plus className="h-4 w-4 mr-2" />
                            New Topic
                        </Button>)}
                    </div>

                    {/* App picker (standalone only) */}
                    <div className="max-w-xs">
                        <ResourcePicker<Application>
                            label="Application"
                            value={selectedAppId}
                            onChange={handleAppSelect}
                            fetcher={async () => applicationsAPI.list()}
                            labelKey="app_name"
                            valueKey="app_id"
                            placeholder="Select an application..."
                        />
                    </div>
                </div>
            )}

            {embedded && (
                <div className="flex items-center justify-between">
                    <p className="text-sm text-muted-foreground">{total} topic{total !== 1 ? 's' : ''}</p>
                    {canWrite && (<Button className="min-h-11" size="sm" onClick={openCreate}>
                        <Plus className="h-4 w-4 mr-1.5" />
                        New Topic
                    </Button>)}
                </div>
            )}

            {/* Table */}
            {loading ? (
                <SkeletonTable rows={5} columns={5} />
            ) : topics.length === 0 ? (
                <EmptyState
                    title="No topics"
                    description="Create topics to organize notifications by category"
                    action={canWrite ? { label: 'New Topic', onClick: openCreate } : undefined}
                />
            ) : (
                <>
                    <div className="border border-border rounded-lg overflow-hidden">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Name</TableHead>
                                    <TableHead className="hidden md:table-cell">Key</TableHead>
                                    <TableHead className="hidden md:table-cell">Subscribers</TableHead>
                                    <TableHead className="hidden lg:table-cell">Updated</TableHead>
                                    <TableHead className="w-10" />
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {topics.map((topic) => (
                                    <TableRow key={topic.id}>
                                        <TableCell className="whitespace-normal [overflow-wrap:anywhere]">
                                            <div>
                                                <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                                                    <span className="min-w-0 break-words font-medium">{topic.name}</span>
                                                    {topic.linked && <Badge variant="outline">Linked · read-only</Badge>}
                                                </div>
                                                {topic.description && (
                                                    <p className="text-xs text-muted-foreground line-clamp-2 max-w-prose">
                                                        {topic.description}
                                                    </p>
                                                )}
                                            </div>
                                        </TableCell>
                                        <TableCell className="hidden md:table-cell max-w-52 whitespace-normal [overflow-wrap:anywhere] font-mono text-xs text-muted-foreground">
                                            {topic.key}
                                        </TableCell>
                                        <TableCell className="hidden md:table-cell">
                                            {topic.linked ? (topic.subscriber_count ?? 0) : (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    className="min-h-11 min-w-11 gap-1.5"
                                                    aria-label={`Subscribers for ${topic.name}, ${topic.subscriber_count ?? 0} total`}
                                                    onClick={() => loadSubscribers(topic)}
                                                >
                                                    <Users className="h-3.5 w-3.5" />
                                                    {topic.subscriber_count ?? 0}
                                                </Button>
                                            )}
                                        </TableCell>
                                        <TableCell className="hidden lg:table-cell text-xs text-muted-foreground">
                                            {timeAgo(topic.updated_at)}
                                        </TableCell>
                                        <TableCell>
                                            {!topic.linked && (
                                                <DropdownMenu modal={false}>
                                                    <DropdownMenuTrigger asChild>
                                                        <Button variant="ghost" size="sm" className="min-h-11 min-w-11" aria-label={`Actions for ${topic.name}`}>
                                                            <MoreHorizontal className="h-4 w-4" />
                                                        </Button>
                                                    </DropdownMenuTrigger>
                                                    <DropdownMenuContent align="end" className="[&_[role=menuitem]]:min-h-11">
                                                        {canWrite && (<DropdownMenuItem onClick={() => openEdit(topic)}>
                                                            <Pencil className="h-3.5 w-3.5 mr-2" />
                                                            Edit
                                                        </DropdownMenuItem>)}
                                                        <DropdownMenuItem onClick={() => loadSubscribers(topic)}>
                                                            <Users className="h-3.5 w-3.5 mr-2" />
                                                            Subscribers
                                                        </DropdownMenuItem>
                                                        {canWrite && (<DropdownMenuItem
                                                            className="text-destructive"
                                                            onClick={() => setDeleteTarget(topic)}
                                                        >
                                                            <Trash2 className="h-3.5 w-3.5 mr-2" />
                                                            Delete
                                                        </DropdownMenuItem>)}
                                                    </DropdownMenuContent>
                                                </DropdownMenu>
                                            )}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </div>

                    {total > PAGE_SIZE && (
                        <Pagination
                            currentPage={page}
                            totalItems={total}
                            pageSize={PAGE_SIZE}
                            onPageChange={setPage}
                        />
                    )}
                </>
            )}

            {/* Topic Editor Panel */}
            {canWrite && (<SlidePanel
                open={showEditor}
                onClose={() => setShowEditor(false)}
                title={editingTopic ? 'Edit Topic' : 'New Topic'}
            >
                <div className="space-y-4 [&_input]:min-h-11 [&_button]:min-h-11">
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-name`}>Name <span className="text-destructive">*</span></Label>
                        <Input id={`${formId}-name`} value={formName} onChange={(e) => setFormName(e.target.value)} placeholder="e.g., Marketing Updates" />
                    </div>
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-key`}>Key <span className="text-destructive">*</span></Label>
                        <Input id={`${formId}-key`} aria-describedby={`${formId}-key-help`} value={formKey} onChange={(e) => setFormKey(e.target.value)} placeholder="e.g., marketing" className="font-mono" />
                        <p id={`${formId}-key-help`} className="text-xs text-muted-foreground">Unique identifier for this topic</p>
                    </div>
                    <div className="space-y-2">
                        <Label htmlFor={`${formId}-description`}>Description</Label>
                        <Textarea id={`${formId}-description`} value={formDesc} onChange={(e) => setFormDesc(e.target.value)} placeholder="Optional topic description" rows={3} />
                    </div>
                    {workflows.length > 0 && (
                        <div className="space-y-2">
                            <Label htmlFor={`${formId}-workflow`}>On Subscribe Workflow (optional)</Label>
                            <Select
                                value={formOnSubscribeTriggerId || 'none'}
                                onValueChange={(val: string) => setFormOnSubscribeTriggerId(val === 'none' ? '' : val)}
                            >
                                <SelectTrigger
                                    id={`${formId}-workflow`}
                                    aria-describedby={`${formId}-workflow-help`}
                                    className="w-full min-w-0 min-h-11 whitespace-normal text-left *:data-[slot=select-value]:min-w-0 *:data-[slot=select-value]:line-clamp-none data-[size=default]:h-auto"
                                >
                                    <SelectValue placeholder="None" className="[overflow-wrap:anywhere]" />
                                </SelectTrigger>
                                <SelectContent position="popper" align="start" className="w-(--radix-select-trigger-width) max-w-(--radix-select-content-available-width)">
                                    <SelectItem value="none" className="min-h-11">None</SelectItem>
                                    {workflows.map((w) => (
                                        <SelectItem key={w.id} value={w.trigger_id} className="min-h-11 whitespace-normal [overflow-wrap:anywhere] [&>span]:min-w-0">
                                            {w.name} ({w.trigger_id})
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                            <p id={`${formId}-workflow-help`} className="text-xs text-muted-foreground">Trigger this workflow for each new subscriber when they are added</p>
                        </div>
                    )}
                    <div className="flex items-center gap-2 pt-2">
                        <Button onClick={handleSave} disabled={saving}>
                            {saving && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
                            {editingTopic ? 'Update' : 'Create'}
                        </Button>
                        <Button variant="outline" onClick={() => setShowEditor(false)}>Cancel</Button>
                    </div>
                </div>
            </SlidePanel>)}

            {/* Subscribers Panel */}
            <SlidePanel
                open={!!subscriberTopic}
                onClose={closeSubscribers}
                title={`Subscribers — ${subscriberTopic?.name || ''}`}
            >
                <div className="space-y-4">
                    {/* Add subscriber */}
                    {canWrite && (<div className="flex items-end gap-2">
                        <div className="min-w-0 flex-1">
                            <Label htmlFor={`${formId}-subscriber`}>Add User</Label>
                            <UserSearchSelect
                                key={subscriberTopic?.id}
                                id={`${formId}-subscriber`}
                                apiKey={apiKey!}
                                value={addUserId || ''}
                                onChange={setAddUserId}
                                disabled={addingSub || loadingSubs || memberError}
                                placeholder="Search users..."
                            />
                        </div>
                        <Button
                            onClick={handleAddSubscriber}
                            className="min-h-11 min-w-11 shrink-0"
                            disabled={!addUserId || addingSub || loadingSubs || memberError}
                            size="sm"
                        >
                            {addingSub ? <Loader2 className="h-4 w-4 animate-spin" /> : 'Add'}
                        </Button>
                    </div>)}

                    {/* Subscriber list */}
                    {loadingSubs ? (
                        <div className="flex items-center justify-center h-20">
                            <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
                        </div>
                    ) : memberError ? (
                        <div role="alert" className="space-y-2">
                            <p>Could not load subscribers.</p>
                            <Button type="button" className="min-h-11" variant="outline"
                                onClick={() => subscriberTopic && loadSubscribers(subscriberTopic, memberPage)}>
                                Try again
                            </Button>
                        </div>
                    ) : subscribers.length === 0 ? (
                        <p className="text-sm text-muted-foreground py-4">No subscribers yet</p>
                    ) : (
                        <div className="space-y-1">
                            {subscribers.map((sub) => (
                                <div
                                    key={sub.id}
                                    className="flex items-center justify-between px-3 py-2 rounded-md hover:bg-muted/50 gap-3"
                                >
                                    <div className="min-w-0">
                                        <p className="text-sm font-medium truncate">
                                            {sub.full_name?.trim() || sub.email || sub.user_id}
                                        </p>
                                        {(sub.email || sub.full_name) && (
                                            <p className="text-xs text-muted-foreground truncate">
                                                {sub.email || sub.full_name}
                                            </p>
                                        )}
                                        <p className="text-[11px] text-muted-foreground font-mono truncate">
                                            {sub.user_id}
                                        </p>
                                        <p className="text-xs text-muted-foreground">
                                            since {timeAgo(sub.created_at)}
                                        </p>
                                    </div>
                                    {canWrite && (<Button
                                        variant="ghost"
                                        size="sm"
                                        className="min-h-11 min-w-11 shrink-0"
                                        aria-label={`Remove ${sub.full_name?.trim() || sub.email || sub.user_id} from topic`}
                                        onClick={() => handleRemoveSubscriber(sub.user_id)}
                                    >
                                        <X className="h-3.5 w-3.5" />
                                    </Button>)}
                                </div>
                            ))}
                        </div>
                    )}

                    {!loadingSubs && !memberError && subscriberTopic && (
                        <div className="[&_button]:min-h-11">
                            {memberTotal <= PAGE_SIZE ? (
                                <Badge variant="secondary" className="mt-2">
                                    {memberTotal} subscriber{memberTotal !== 1 ? 's' : ''}
                                </Badge>
                            ) : (
                                <Pagination currentPage={memberPage} totalItems={memberTotal} pageSize={PAGE_SIZE}
                                    onPageChange={next => loadSubscribers(subscriberTopic, next)} />
                            )}
                        </div>
                    )}
                </div>
            </SlidePanel>

            {/* Delete Confirm */}
            {canWrite && (<ConfirmDialog
                open={!!deleteTarget}
                onOpenChange={(open) => !open && setDeleteTarget(null)}
                onConfirm={handleDelete}
                title="Delete Topic"
                description={deleteTarget ? `Are you sure you want to delete "${deleteTarget.name}"? All subscriptions will be removed.` : ''}
                confirmLabel="Delete"
                variant="destructive"
            />)}
        </div>
    );
};

export default TopicsList;
