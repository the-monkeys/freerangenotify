import { loadWorkflowCatalog } from '../../lib/workflowCatalog';
import { useWorkflowAccess } from './useWorkflowAccess';
import React, { useState, useEffect } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { readDashboardScope, withDashboardScope, localWorkflows } from '../../lib/dashboardScope';
import { workflowsAPI, applicationsAPI } from '../../services/api';
import type { WorkflowExecution, ExecutionStatus, Application, Workflow } from '../../types';
import { useApiQuery } from '../../hooks/use-api-query';
import ResourcePicker from '../../components/ResourcePicker';
import SkeletonTable from '../../components/SkeletonTable';
import EmptyState from '../../components/EmptyState';
import ExecutionTimeline from '../../components/workflows/ExecutionTimeline';
import { Pagination } from '../../components/Pagination';
import { Badge } from '../../components/ui/badge';
import { Button } from '../../components/ui/button';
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
import { ChevronDown, ChevronRight, Activity, StopCircle, Loader2 } from 'lucide-react';
import { timeAgo } from '../../lib/utils';
import { toast } from 'sonner';

const statusBadge: Record<ExecutionStatus, { variant: 'default' | 'secondary' | 'destructive' | 'outline'; label: string }> = {
    running: { variant: 'default', label: 'Running' },
    paused: { variant: 'secondary', label: 'Paused' },
    completed: { variant: 'outline', label: 'Completed' },
    failed: { variant: 'destructive', label: 'Failed' },
    cancelled: { variant: 'secondary', label: 'Cancelled' },
};

const PAGE_SIZE = 15;

const WorkflowExecutions: React.FC = () => {
    const navigate = useNavigate();
    const [searchParams] = useSearchParams();
    const routeScope = readDashboardScope(searchParams.get('scope'));
    const [apiKey, setApiKey] = useState<string | null>(
        searchParams.has('scope') ? routeScope : localStorage.getItem('last_api_key')
    );
    const [selectedAppId, setSelectedAppId] = useState<string | null>(
        routeScope?.split(':')[1] || localStorage.getItem('last_app_id')
    );
    const { canWrite } = useWorkflowAccess(selectedAppId);
    const workflowIdFromUrl = searchParams.get('workflow_id');
    const [workflowFilter, setWorkflowFilter] = useState<string>(workflowIdFromUrl || 'all');

    useEffect(() => {
        if (workflowIdFromUrl && workflowIdFromUrl !== workflowFilter) {
            setWorkflowFilter(workflowIdFromUrl);
        }
    }, [workflowIdFromUrl]);
    const [statusFilter, setStatusFilter] = useState<ExecutionStatus | 'all'>('all');
    const [page, setPage] = useState(1);
    const [expandedId, setExpandedId] = useState<string | null>(null);
    const [cancellingId, setCancellingId] = useState<string | null>(null);
    const [confirmedCancellations, setConfirmedCancellations] = useState<{ apiKey: string | null; ids: Set<string> }>({ apiKey: null, ids: new Set() });

    const offset = (page - 1) * PAGE_SIZE;

    const { data, loading, refetch } = useApiQuery(
        () => workflowsAPI.listExecutions(
            apiKey!,
            PAGE_SIZE,
            offset,
            workflowFilter === 'all' ? undefined : workflowFilter,
            statusFilter === 'all' ? undefined : statusFilter
        ),
        [apiKey, offset, workflowFilter, statusFilter],
        { enabled: !!apiKey }
    );

    const { data: workflowsData } = useApiQuery(
        () => loadWorkflowCatalog(apiKey!),
        [apiKey],
        { enabled: !!apiKey }
    );
    const workflows: Workflow[] = localWorkflows(workflowsData?.workflows, apiKey, selectedAppId);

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

    const handleCancel = async (execId: string) => {
        if (!canWrite || !apiKey) return;
        setCancellingId(execId);
        try {
            await workflowsAPI.cancelExecution(apiKey, execId);
            setConfirmedCancellations(previous => ({
                apiKey,
                ids: new Set([...(previous.apiKey === apiKey ? previous.ids : []), execId]),
            }));
            toast.success('Execution cancelled');
            await refetch();
        } catch {
            toast.error('Failed to cancel execution');
        } finally {
            setCancellingId(null);
        }
    };

    // Search can briefly lag a confirmed cancellation. Keep the accepted status
    // visible while retaining any later terminal result returned by the server.
    const executions: WorkflowExecution[] = (data?.executions || []).map(execution =>
        confirmedCancellations.apiKey === apiKey && confirmedCancellations.ids.has(execution.id)
            && (execution.status === 'running' || execution.status === 'paused')
            ? { ...execution, status: 'cancelled' }
            : execution
    );
    const total: number = data?.total || 0;

    const filtered = statusFilter === 'all'
        ? executions
        : executions.filter(e => e.status === statusFilter);

    if (!apiKey) {
        return (
            <div className="p-6 max-w-6xl mx-auto space-y-6">
                <h1 className="text-2xl font-semibold text-foreground">Workflow Executions</h1>
                <div className="max-w-xs">
                    <ResourcePicker<Application>
                        label="Application"
                        value={selectedAppId}
                        onChange={handleAppSelect}
                        fetcher={async () => applicationsAPI.list()}
                        labelKey="app_name"
                        valueKey="app_id"
                        placeholder="Select an application..."
                        hint="Select an app to view executions"
                    />
                </div>
            </div>
        );
    }

    return (
        <div className="p-6 max-w-6xl mx-auto space-y-6">
            {/* Header */}
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div className="flex items-center gap-3">
                    <Activity className="h-5 w-5 text-muted-foreground" />
                    <h1 className="text-2xl font-semibold text-foreground">Workflow Executions</h1>
                </div>
                <Button type="button" variant="outline" className="min-h-11" onClick={() => navigate(withDashboardScope('/workflows', apiKey))}>
                    Back to Workflows
                </Button>
                <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
                    <Select
                        value={workflowFilter}
                        onValueChange={(v) => { setWorkflowFilter(v); setPage(1); }}
                    >
                        <SelectTrigger className="w-full min-h-11 sm:w-[200px]" aria-label="Workflow filter">
                            <SelectValue placeholder="All workflows" />
                        </SelectTrigger>
                        <SelectContent className="max-w-[calc(100vw-2rem)]">
                            <SelectItem value="all" className="min-h-11">All Workflows</SelectItem>
                            {workflows.map((w) => (
                                <SelectItem key={w.id} value={w.id} className="min-h-11 whitespace-normal break-words">
                                    {w.name} ({w.trigger_id})
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                    <Select value={statusFilter} onValueChange={(v) => { setStatusFilter(v as ExecutionStatus | 'all'); setPage(1); }}>
                        <SelectTrigger className="w-full min-h-11 sm:w-[160px]" aria-label="Execution status">
                            <SelectValue placeholder="All statuses" />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value="all" className="min-h-11">All Statuses</SelectItem>
                            <SelectItem value="running" className="min-h-11">Running</SelectItem>
                            <SelectItem value="paused" className="min-h-11">Paused</SelectItem>
                            <SelectItem value="completed" className="min-h-11">Completed</SelectItem>
                            <SelectItem value="failed" className="min-h-11">Failed</SelectItem>
                            <SelectItem value="cancelled" className="min-h-11">Cancelled</SelectItem>
                        </SelectContent>
                    </Select>
                </div>
            </div>

            {total > 0 && (
                <p className="text-sm text-muted-foreground">
                    {total} execution{total !== 1 ? 's' : ''} total
                    {workflowFilter !== 'all' && workflows.find(w => w.id === workflowFilter) && (
                        <> for <strong>{workflows.find(w => w.id === workflowFilter)?.name}</strong></>
                    )}
                </p>
            )}

            {/* Table */}
            {loading ? (
                <SkeletonTable rows={6} columns={5} />
            ) : filtered.length === 0 ? (
                <EmptyState
                    title="No executions found"
                    description={statusFilter !== 'all' ? 'Try a different status filter' : 'Trigger a workflow to see executions here'}
                />
            ) : (
                <>
                    <div className="border border-border rounded-lg overflow-hidden">
                        <Table className="max-lg:block">
                            <TableHeader className="max-lg:sr-only">
                                <TableRow>
                                    <TableHead className="w-8" />
                                    <TableHead>Execution ID</TableHead>
                                    <TableHead>Workflow</TableHead>
                                    <TableHead>User</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead>Started</TableHead>
                                    <TableHead className="text-right">Actions</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody className="max-lg:block">
                                {filtered.map((exec) => {
                                    const isExpanded = expandedId === exec.id;
                                    const badge = statusBadge[exec.status] || statusBadge.running;

                                    return (
                                        <React.Fragment key={exec.id}>
                                            <TableRow
                                                className="cursor-pointer hover:bg-muted/50 max-lg:grid max-lg:grid-cols-[auto_minmax(0,1fr)_auto] max-lg:items-center max-lg:p-2"
                                                onClick={() => setExpandedId(isExpanded ? null : exec.id)}
                                            >
                                                <TableCell className="max-lg:p-0">
                                                    <Button type="button" variant="ghost" className="h-11 w-11 p-0" aria-label={`${isExpanded ? 'Collapse' : 'Expand'} execution ${exec.id}`} aria-expanded={isExpanded} onClick={(e) => { e.stopPropagation(); setExpandedId(isExpanded ? null : exec.id); }}>
                                                    {isExpanded
                                                        ? <ChevronDown className="h-4 w-4 text-muted-foreground" />
                                                        : <ChevronRight className="h-4 w-4 text-muted-foreground" />
                                                    }
                                                    </Button>
                                                </TableCell>
                                                <TableCell className="font-mono text-xs max-lg:col-span-full max-lg:flex max-lg:flex-wrap max-lg:justify-between max-lg:gap-x-2 max-lg:py-1 max-lg:whitespace-normal max-lg:[overflow-wrap:anywhere]">
                                                    <span aria-hidden="true" className="font-sans text-muted-foreground lg:hidden">Execution ID</span>
                                                    {exec.id.slice(0, 12)}…
                                                </TableCell>
                                                <TableCell className="font-mono text-xs text-muted-foreground max-lg:col-span-full max-lg:flex max-lg:flex-wrap max-lg:justify-between max-lg:gap-x-2 max-lg:py-1 max-lg:whitespace-normal max-lg:[overflow-wrap:anywhere]">
                                                    <span aria-hidden="true" className="font-sans text-muted-foreground lg:hidden">Workflow</span>
                                                    {exec.workflow_id.slice(0, 12)}…
                                                </TableCell>
                                                <TableCell className="font-mono text-xs text-muted-foreground max-lg:col-span-full max-lg:flex max-lg:flex-wrap max-lg:justify-between max-lg:gap-x-2 max-lg:py-1 max-lg:whitespace-normal max-lg:[overflow-wrap:anywhere]">
                                                    <span aria-hidden="true" className="font-sans text-muted-foreground lg:hidden">User</span>
                                                    {exec.user_id.slice(0, 12)}…
                                                </TableCell>
                                                <TableCell className="max-lg:col-start-2 max-lg:row-start-1 max-lg:px-1">
                                                    <Badge variant={badge.variant}>{badge.label}</Badge>
                                                </TableCell>
                                                <TableCell className="text-xs text-muted-foreground max-lg:col-span-full max-lg:flex max-lg:flex-wrap max-lg:justify-between max-lg:gap-x-2 max-lg:py-1 max-lg:whitespace-normal max-lg:[overflow-wrap:anywhere]">
                                                    <span aria-hidden="true" className="font-sans text-muted-foreground lg:hidden">Started</span>
                                                    {timeAgo(exec.started_at)}
                                                </TableCell>
                                                <TableCell className="text-right max-lg:col-start-3 max-lg:row-start-1 max-lg:p-0">
                                                    {canWrite && exec.status === 'running' && (
                                                        <Button
                                                            type="button" className="h-11 w-11 p-0" aria-label={`Cancel execution ${exec.id}`}
                                                            variant="ghost"
                                                            size="sm"
                                                            onClick={(e) => {
                                                                e.stopPropagation();
                                                                handleCancel(exec.id);
                                                            }}
                                                            disabled={cancellingId === exec.id}
                                                        >
                                                            {cancellingId === exec.id
                                                                ? <Loader2 className="h-3.5 w-3.5 animate-spin" />
                                                                : <StopCircle className="h-3.5 w-3.5" />
                                                            }
                                                        </Button>
                                                    )}
                                                </TableCell>
                                            </TableRow>

                                            {/* Expanded detail row */}
                                            {isExpanded && (
                                                <TableRow className="max-lg:block">
                                                    <TableCell colSpan={7} className="bg-muted/30 px-3 py-4 whitespace-normal max-lg:block lg:px-8 [overflow-wrap:anywhere]">
                                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-6 [&>div]:min-w-0">
                                                            <div>
                                                                <h4 className="text-sm font-medium text-foreground mb-3">
                                                                    Step Timeline
                                                                </h4>
                                                                <ExecutionTimeline
                                                                    stepResults={exec.step_results}
                                                                    executionStatus={exec.status}
                                                                    appId={selectedAppId || undefined}
                                                                    environmentId={readDashboardScope(apiKey)?.split(':')[2]}
                                                                />
                                                            </div>
                                                            <div>
                                                                <h4 className="text-sm font-medium text-foreground mb-2">
                                                                    Payload
                                                                </h4>
                                                                <pre className="text-xs bg-muted p-3 rounded-md whitespace-pre-wrap overflow-auto max-h-48 font-mono">
                                                                    {JSON.stringify(exec.payload, null, 2)}
                                                                </pre>
                                                                {exec.transaction_id && (
                                                                    <p className="mt-2 text-xs text-muted-foreground">
                                                                        Transaction: <span className="font-mono">{exec.transaction_id}</span>
                                                                    </p>
                                                                )}
                                                            </div>
                                                        </div>
                                                    </TableCell>
                                                </TableRow>
                                            )}
                                        </React.Fragment>
                                    );
                                })}
                            </TableBody>
                        </Table>
                    </div>

                </>
            )}
            {!loading && total > PAGE_SIZE && (
                <Pagination
                    currentPage={page}
                    totalItems={total}
                    pageSize={PAGE_SIZE}
                    onPageChange={setPage}
                />
            )}
        </div>
    );
};

export default WorkflowExecutions;
