import { loadWorkflowCatalog } from '../../lib/workflowCatalog';
import { duplicateWorkflowSteps } from '../../lib/workflow-branches';
import React, { useState, useMemo, useEffect } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { readDashboardScope, withDashboardScope } from '../../lib/dashboardScope';
import { workflowsAPI, applicationsAPI } from '../../services/api';
import type { Workflow, Application } from '../../types';
import { useApiQuery } from '../../hooks/use-api-query';
import { useWorkflowAccess } from './useWorkflowAccess';
import { useDebounce } from '../../hooks/use-debounce';
import ResourcePicker from '../../components/ResourcePicker';
import SkeletonTable from '../../components/SkeletonTable';
import EmptyState from '../../components/EmptyState';
import ConfirmDialog from '../../components/ConfirmDialog';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from '../../components/ui/select';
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
import { MoreHorizontal, Plus, Workflow as WorkflowIcon } from 'lucide-react';
import { toast } from 'sonner';
import { timeAgo } from '../../lib/utils';
import { Switch } from '@/components/ui/switch';
import { Badge } from '@/components/ui/badge';



interface WorkflowsListProps {
    apiKey?: string;
    appId?: string;
    embedded?: boolean;
    canWrite?: boolean;
}

const WorkflowsList: React.FC<WorkflowsListProps> = ({ apiKey: propApiKey, appId, embedded, canWrite: embeddedCanWrite }) => {
    const navigate = useNavigate();
    const [params, setParams] = useSearchParams();
    const hasRouteScope = params.has('scope');
    const routeScope = readDashboardScope(params.get('scope'));

    // App context (used when not embedded)
    const [lastAppId, setLastAppId] = useState(() => localStorage.getItem('last_app_id'));
    const [lastApiKey, setLastApiKey] = useState(() => localStorage.getItem('last_api_key'));
    const selectedAppId = hasRouteScope ? routeScope?.split(':')[1] ?? null : lastAppId;
    const apiKey = propApiKey || (hasRouteScope ? routeScope : lastApiKey);
    const scopeAppId = appId || selectedAppId;
    const { app: selectedApp, loading: loadingSelectedApp, canWrite: standaloneCanWrite } =
        useWorkflowAccess(embedded ? null : selectedAppId);
    const canWrite = embedded ? embeddedCanWrite === true : standaloneCanWrite;
    const selectedAppLabel = selectedApp?.app_id === selectedAppId ? selectedApp?.app_name : undefined;
    const pickerPlaceholder = selectedAppId
        ? (loadingSelectedApp ? 'Loading application…' : 'Application unavailable')
        : 'Select an application...';

    // Filters
    const [statusFilter, setStatusFilter] = useState('all');
    const [search, setSearch] = useState('');
    const debouncedSearch = useDebounce(search, 150); // Faster live search feel

    // Data
    const { data, loading, error, refetch } = useApiQuery(
        () => loadWorkflowCatalog(apiKey!),
        [apiKey],
        {
            enabled: !!apiKey,
            cacheKey: `workflows-list-${apiKey}`
        }
    );

    // Delete
    const [deleteTarget, setDeleteTarget] = useState<Workflow | null>(null);
    const [deleting, setDeleting] = useState(false);

    // Auto-select first app if none selected and not embedded
    useEffect(() => {
        if (!embedded && !apiKey) {
            applicationsAPI.list().then(apps => {
                if (apps && apps.length > 0) {
                    handleAppSelect(apps[0].app_id);
                }
            }).catch(() => { });
        }
    }, [embedded, apiKey]);

    // Filter workflows
    const workflows = useMemo(() => {
        let items = data?.workflows || [];
        if (statusFilter !== 'all') {
            items = items.filter(w => w.status === statusFilter);
        }
        if (debouncedSearch) {
            const q = debouncedSearch.toLowerCase();
            items = items.filter(w => w.name.toLowerCase().includes(q));
        }
        return items;
    }, [data, statusFilter, debouncedSearch]);

    const handleAppSelect = async (appId: string | null) => {
        if (!appId) return; // Prevent deselection
        try {
            const app = await applicationsAPI.get(appId);
            if (app) {
                setLastAppId(app.app_id);
                setLastApiKey(app.api_key);
                localStorage.setItem('last_app_id', app.app_id);
                localStorage.setItem('last_api_key', app.api_key);
                const scope = readDashboardScope(app.api_key);
                setParams(previous => {
                    const next = new URLSearchParams(previous);
                    if (scope) next.set('scope', scope);
                    else next.delete('scope');
                    return next;
                }, { replace: true });
            }
        } catch {
            toast.error('Failed to load application');
        }
    };

    const handleDelete = async () => {
        if (!canWrite || !deleteTarget || !apiKey) return;
        setDeleting(true);
        try {
            await workflowsAPI.delete(apiKey, deleteTarget.id);
            toast.success('Workflow deleted');
            setDeleteTarget(null);
            refetch();
        } catch {
            toast.error('Failed to delete workflow');
        } finally {
            setDeleting(false);
        }
    };

    const handleToggleStatus = async (w: Workflow) => {
        if (!canWrite || !apiKey) return;
        const newStatus = w.status === 'active' ? 'inactive' : 'active';
        try {
            await workflowsAPI.update(apiKey, w.id, { status: newStatus });
            toast.success(`Workflow ${newStatus === 'active' ? 'activated' : 'deactivated'}`);
            refetch();
        } catch {
            toast.error('Failed to update workflow status');
        }
    };

    const handleDuplicate = async (w: Workflow) => {
        if (!canWrite || !apiKey) return;
        try {
            await workflowsAPI.create(apiKey, {
                name: `${w.name} (copy)`,
                description: w.description,
                trigger_id: `${w.trigger_id}_copy`,
                steps: duplicateWorkflowSteps(w.steps),
            });
            toast.success('Workflow duplicated');
            refetch();
        } catch {
            toast.error('Failed to duplicate workflow');
        }
    };

    // Standalone mode without apiKey — show app picker
    if (!apiKey && !embedded) {
        return (
            <div className="p-6 max-w-6xl mx-auto space-y-6">
                <h1 className="text-2xl font-semibold text-foreground">Workflows</h1>
                <div className="max-w-xs">
                    <ResourcePicker<Application>
                        label="Application"
                        value={selectedAppId}
                        selectedLabel={selectedAppLabel}
                        onChange={handleAppSelect}
                        fetcher={async () => applicationsAPI.list()}
                        labelKey="app_name"
                        valueKey="app_id"
                        placeholder={pickerPlaceholder}
                        clearable={false}
                        hint="Workflows are scoped to an application"
                    />
                </div>
                <EmptyState
                    title="Select an application"
                    description="Choose an app above to view its workflows"
                    icon={<WorkflowIcon className="h-12 w-12" />}
                    action={{ label: 'Go to Applications', onClick: () => navigate('/apps') }}
                />
            </div>
        );
    }

    const total = data?.total ?? data?.workflows?.length ?? 0;
    return (
        <div className={embedded ? 'space-y-4' : 'p-6 max-w-6xl mx-auto space-y-6'}>
            {/* Header */}
            {!embedded && (
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div>
                        <h1 className="text-2xl font-semibold text-foreground">Workflows</h1>
                        <p className="text-sm text-muted-foreground mt-1">
                            Multi-step notification flows
                        </p>
                    </div>
                    <div className="grid w-full grid-cols-1 gap-2 min-[390px]:grid-cols-2 sm:flex sm:w-auto sm:flex-wrap sm:items-center">
                        <Button type="button" variant="outline" className="min-h-11" onClick={() => navigate(withDashboardScope('/workflows/executions', apiKey))}>
                            Execution History
                        </Button>
                        {canWrite && <Button type="button" className="min-h-11" onClick={() => navigate(withDashboardScope('/workflows/new', apiKey))}>
                            <Plus className="h-4 w-4 mr-2" />
                            New Workflow
                        </Button>}
                    </div>
                </div>
            )}

            {embedded && (
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <p className="text-sm text-muted-foreground">
                        {error ? 'Workflows unavailable' : loading ? 'Loading workflows…' : `${total} workflow${total !== 1 ? 's' : ''}`}
                    </p>
                    <div className="grid w-full grid-cols-1 gap-2 min-[390px]:grid-cols-2 sm:flex sm:w-auto sm:flex-wrap sm:items-center">
                        <Button type="button" variant="outline" className="min-h-11" onClick={() => navigate(withDashboardScope('/workflows/executions', apiKey))}>
                            Execution History
                        </Button>
                        {canWrite && <Button type="button" className="min-h-11" size="sm" onClick={() => navigate(withDashboardScope('/workflows/new', apiKey))}>
                            <Plus className="h-4 w-4 mr-1.5" />
                            New Workflow
                        </Button>}
                    </div>
                </div>
            )}

            {/* App picker (standalone only) */}
            {!embedded && (
                <div className="max-w-xs">
                    <ResourcePicker<Application>
                        label="Application"
                        value={selectedAppId}
                        selectedLabel={selectedAppLabel}
                        onChange={handleAppSelect}
                        fetcher={async () => applicationsAPI.list()}
                        labelKey="app_name"
                        valueKey="app_id"
                        placeholder={pickerPlaceholder}
                        clearable={false}
                        hint="Workflows are scoped to an application"
                    />
                </div>
            )}

            {/* Content */}
            {apiKey && (
                <>
                    {/* Filters */}
                    <div className="flex flex-wrap items-center gap-3">
                        <div className="w-full sm:w-40">
                            <Select value={statusFilter} onValueChange={setStatusFilter}>
                                <SelectTrigger className="w-full min-h-11" aria-label="Workflow status">
                                    <SelectValue placeholder="Status" />
                                </SelectTrigger>
                                <SelectContent position="popper" align="start" collisionPadding={12} className="w-(--radix-select-trigger-width)">
                                    <SelectItem className="min-h-11" value="all">All Statuses</SelectItem>
                                    <SelectItem className="min-h-11" value="draft">Draft</SelectItem>
                                    <SelectItem className="min-h-11" value="active">Active</SelectItem>
                                    <SelectItem className="min-h-11" value="inactive">Inactive</SelectItem>
                                </SelectContent>
                            </Select>
                        </div>
                        <Input
                            aria-label="Search workflows"
                            placeholder="Search workflows..."
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            className="w-full min-w-0 sm:w-auto sm:flex-1 min-h-11"
                        />
                    </div>

                    {/* Loading */}
                    {loading && <SkeletonTable rows={5} columns={6} />}

                    {!loading && error && (
                        <div role="alert" className="flex flex-wrap items-center gap-3 text-sm">
                            Could not load the complete workflow list.
                            <Button type="button" className="min-h-11" variant="outline" onClick={() => void refetch()}>
                                Retry workflows
                            </Button>
                        </div>
                    )}

                    {/* Empty */}
                    {!loading && !error && workflows.length === 0 && (
                        <EmptyState
                            title={total ? "No matching workflows" : "No workflows yet"}
                            description={total ? "Try another name or status." : canWrite ? "Create your first multi-step notification flow" : "No workflows match this view."}
                            icon={<WorkflowIcon className="h-12 w-12" />}
                            action={canWrite && !total ? { label: 'Create Workflow', onClick: () => navigate(withDashboardScope('/workflows/new', apiKey)) } : undefined}
                        />
                    )}

                    {/* Table */}
                    {!loading && !error && workflows.length > 0 && (
                        <div className="border border-border rounded-lg overflow-hidden">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Name</TableHead>
                                        <TableHead className="hidden md:table-cell">Trigger ID</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="hidden md:table-cell">Steps</TableHead>
                                        <TableHead className="hidden md:table-cell">Version</TableHead>
                                        <TableHead className="hidden lg:table-cell">Updated</TableHead>
                                        <TableHead className="w-10" />
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {workflows.map(w => {
                                        const linked = Boolean(scopeAppId && w.app_id && w.app_id !== scopeAppId);
                                        return (
                                            <TableRow
                                                key={w.id}
                                                className={linked || !canWrite ? undefined : "cursor-pointer hover:bg-muted/50"}
                                                onClick={linked || !canWrite ? undefined : () => navigate(withDashboardScope(`/workflows/${w.id}`, apiKey))}
                                            >
                                                <TableCell className="font-medium whitespace-normal [overflow-wrap:anywhere]">
                                                    {w.name}
                                                    {linked && <span className="block text-xs font-normal text-muted-foreground">Linked · read-only</span>}
                                                </TableCell>
                                                <TableCell className="hidden md:table-cell">
                                                    <code className="whitespace-normal [overflow-wrap:anywhere] text-xs bg-muted px-1.5 py-0.5 rounded">
                                                        {w.trigger_id}
                                                    </code>
                                                </TableCell>
                                                <TableCell onClick={(e) => e.stopPropagation()}>
                                                    <div className="flex items-center gap-2">
                                                        {canWrite && !linked && (
                                                            <Switch className="relative after:absolute after:-inset-x-[7px] after:-inset-y-[14px]" aria-label={`Toggle ${w.name}`} checked={w.status === 'active'} onCheckedChange={() => handleToggleStatus(w)} />
                                                        )}
                                                        <Badge variant="outline">{w.status}</Badge>
                                                    </div>
                                                </TableCell>
                                                <TableCell className="hidden md:table-cell">{w.steps?.length ?? 0}</TableCell>
                                                <TableCell className="hidden md:table-cell">v{w.version}</TableCell>
                                                <TableCell className="hidden lg:table-cell text-muted-foreground text-sm">
                                                    {w.updated_at ? timeAgo(w.updated_at) : '—'}
                                                </TableCell>
                                                <TableCell onClick={(e) => e.stopPropagation()}>
                                                    {canWrite && !linked && (
                                                        <DropdownMenu modal={false}>
                                                            <DropdownMenuTrigger asChild>
                                                                <Button type="button" aria-label={`Actions for ${w.name}`} variant="ghost" size="sm" className="h-11 w-11 p-0">
                                                                    <MoreHorizontal className="h-4 w-4" />
                                                                </Button>
                                                            </DropdownMenuTrigger>
                                                            <DropdownMenuContent align="end">
                                                                <DropdownMenuItem className="min-h-11" onClick={() => navigate(withDashboardScope(`/workflows/${w.id}`, apiKey))}>
                                                                    Edit
                                                                </DropdownMenuItem>
                                                                <DropdownMenuItem className="min-h-11" onClick={() => handleDuplicate(w)}>
                                                                    Duplicate
                                                                </DropdownMenuItem>
                                                                <DropdownMenuItem
                                                                    className="min-h-11 text-destructive"
                                                                    onClick={() => setDeleteTarget(w)}
                                                                >
                                                                    Delete
                                                                </DropdownMenuItem>
                                                            </DropdownMenuContent>
                                                        </DropdownMenu>
                                                    )}
                                                </TableCell>
                                            </TableRow>
                                        );
                                    })}
                                </TableBody>
                            </Table>
                        </div>
                    )}
                </>
            )}

            {/* Delete confirm */}
            <ConfirmDialog
                open={canWrite && !!deleteTarget}
                onOpenChange={() => setDeleteTarget(null)}
                title="Delete Workflow"
                description={`Are you sure you want to delete "${deleteTarget?.name}"? This action cannot be undone.`}
                confirmLabel="Delete"
                variant="destructive"
                loading={deleting}
                onConfirm={handleDelete}
            />
        </div>
    );
};

export default WorkflowsList;
