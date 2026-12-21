import { loadWorkflowCatalog } from '../lib/workflowCatalog';
import { localWorkflows } from '../lib/dashboardScope';
import React, { useEffect, useState, useMemo, useCallback, useRef } from 'react';
import { expireApiQueryCache, getApiQueryCacheRevision, mutateApiQueryCache, useApiQuery } from '../hooks/use-api-query';
import { mergeFetchedHistory, startHistoryRevalidation, upsertCreatedHistory } from '../lib/history-revalidation';
import { useBillingState } from '../hooks/use-billing-state';
import { billingAPI, notificationsAPI, usersAPI, templatesAPI, quickSendAPI, topicsAPI, digestRulesAPI, mediaAPI } from '../services/api';
import type { Notification, NotificationRequest, Template, BroadcastNotificationRequest } from '../types';
import { useAuth } from '../contexts/AuthContext';
import VerifyPhoneDialog from './VerifyPhoneDialog';
import { Button } from './ui/button';
import { Card, CardContent, CardHeader, CardTitle } from './ui/card';
import { Pagination } from './Pagination';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from './ui/dialog';
import { Input } from './ui/input';
import { Label } from './ui/label';

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select';
import { Badge } from './ui/badge';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from './ui/table';
import { Checkbox } from './ui/checkbox';
import { Tabs, TabsContent, TabsList, TabsTrigger } from './ui/tabs';
import { SlidePanel } from './ui/slide-panel';
import { CheckSquare, Archive, Eye, X, Send, Clock, Layers, XCircle, Download, UploadCloud, FileText, AlertCircle } from 'lucide-react';
import { toast } from 'sonner';
import { extractErrorMessage } from '../lib/utils';
import { TimezonePicker } from './TimezonePicker';
import { localInTimezoneToISO, formatInTimezone, nowInTimezone } from '../lib/timezone';
import Papa from 'papaparse';
import EditablePreviewPanel from './templates/EditablePreviewPanel';
import WhatsAppPreview from './whatsapp/WhatsAppPreview';
import RichContentEditor, { emptyRichContent, isRichContentEmpty, richContentToPayload, type RichContentData } from './notifications/RichContentEditor';
import ChannelPreview from './channels/ChannelPreview';
import UserSearchSelect from './UserSearchSelect';
import UserMultiSelect from './UserMultiSelect';
import CostEstimate from './notifications/CostEstimate';
import FailureContext from './notifications/FailureContext';
import { DeliveryChannelOptions } from './notifications/DeliveryChannelOptions';
import { WebhookProviderGuidance } from './notifications/WebhookProviderGuidance';
import { NotificationHistoryTitle, notificationLabel, wrapIdentifier } from './notifications/NotificationHistoryTitle';
import { NotificationSnoozeActions } from './notifications/NotificationSnoozeActions';

interface AppNotificationsProps {
    apiKey: string;
    canWrite?: boolean;
    webhooks?: Record<string, string>;
    appId?: string;
    providersLoading?: boolean;
    providersError?: string | null;
    onUnreadCount?: (count: number) => void;
	ownerPhoneVerified?: boolean;
	ownerUserId?: string;
	onOwnerPhoneVerified?: () => Promise<void> | void;
}

const createEmptyForm = (): NotificationRequest => ({
    user_id: '',
    channel: 'email',
    priority: 'normal',
    template_id: '',
    data: {},
    scheduled_at: undefined,
    recurrence: undefined
});

const parseCustomData = (raw: string) => {
    if (!raw) return {};
    try {
        return JSON.parse(raw);
    } catch {
        return null;
    }
};

// Format YYYY-MM-DD → "10 Feb 2026" for template display
function formatDateForTemplate(isoDate: string): string {
    if (!isoDate || isoDate.length < 10) return isoDate;
    const d = new Date(isoDate.slice(0, 10));
    return isNaN(d.getTime()) ? isoDate : d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
}
// Parse "10 Feb 2026" or similar → YYYY-MM-DD for input type="date"
function toISODateOnly(val: string): string {
    if (!val) return '';
    if (/^\d{4}-\d{2}-\d{2}$/.test(val)) return val;
    const d = new Date(val);
    return isNaN(d.getTime()) ? '' : d.toISOString().slice(0, 10);
}

// Convert datetime-local value (YYYY-MM-DDTHH:mm) in given timezone to ISO UTC string
function scheduleToISO(datetimeLocal: string, timezone: string): string | undefined {
    return localInTimezoneToISO(datetimeLocal, timezone);
}

/** Sorts template variables by the order they first appear in the template body. */
function sortVariablesByAppearance(variables: string[], body: string): string[] {
    return [...variables].sort((a, b) => {
        const ia = body.indexOf(`{{${a}}}`);
        const ib = body.indexOf(`{{${b}}}`);
        return (ia === -1 ? Infinity : ia) - (ib === -1 ? Infinity : ib);
    });
}

// Constrain long names in both selected values and portalled menus.
const NOTIFICATION_SELECT_CLASS = 'w-full min-w-0 min-h-11 data-[size=default]:h-auto whitespace-normal text-left [overflow-wrap:anywhere] *:data-[slot=select-value]:min-w-0 *:data-[slot=select-value]:line-clamp-none';

function NotificationOptions({ children }: React.PropsWithChildren) {
    return (
        <SelectContent
            position="popper" align="start" collisionPadding={12}
            className="min-w-0 w-(--radix-select-trigger-width) max-w-[calc(100vw-1.5rem)] [&_[role=option]]:min-h-11 [&_[role=option]]:whitespace-normal [&_[role=option]]:[overflow-wrap:anywhere] [&_[role=option]>span]:min-w-0"
        >
            {children}
        </SelectContent>
    );
}

const SEND_FORM_SHELL_CLASS = 'rounded-xl border border-border/80 bg-muted/35 p-5 space-y-4';
const SEND_FORM_INFO_CLASS = 'text-sm text-muted-foreground';
const SEND_FORM_SECTION_CLASS = 'rounded-lg border border-border bg-background';
type PreviewSource = 'quick' | 'advanced' | 'broadcast';

const AppNotifications: React.FC<AppNotificationsProps> = ({ apiKey, canWrite = true, appId, webhooks, providersLoading, providersError, onUnreadCount, ownerPhoneVerified, ownerUserId, onOwnerPhoneVerified }) => {
    const [page, setPage] = useState(1);
    const [pageSize] = useState(20);
    const [filters, setFilters] = useState<{ status?: string; channel?: string; from?: string; to?: string }>({});
    const notificationsCacheKey = `notifs-${apiKey}-${page}-${JSON.stringify(filters)}`;

    // 1. Notifications List
    const {
        data: notifsData,
        loading: notifsLoading,
        error: historyError,
        refetch: refreshNotifications
    } = useApiQuery(
        () => notificationsAPI.list(apiKey, page, pageSize, filters),
        [apiKey, page, pageSize, filters],
        {
            cacheKey: notificationsCacheKey,
            staleTime: 30000,
        }
    );

    // The query hook retains previous data while it starts a new request.
    // Keep controls mounted, but never offer a previous filter's receipts.
    const [activeHistoryKey, setActiveHistoryKey] = useState(notificationsCacheKey);
    const [retryingKey, setRetryingKey] = useState<string | null>(null);
    useEffect(() => setActiveHistoryKey(notificationsCacheKey), [notificationsCacheKey]);
    const historyLoading = notifsLoading || activeHistoryKey !== notificationsCacheKey || retryingKey === notificationsCacheKey;
    const visibleHistory = historyLoading || historyError ? null : notifsData;
    const notifications = useMemo(() => visibleHistory?.notifications || [], [visibleHistory]);
    const totalNotifications = visibleHistory?.total || 0;
    const activeHistoryTab = useRef<HTMLButtonElement>(null);
    const retryHistory = async () => {
        activeHistoryTab.current?.focus();
        setRetryingKey(notificationsCacheKey);
        try {
            await refreshNotifications();
        } finally {
            setRetryingKey(current => current === notificationsCacheKey ? null : current);
        }
    };

    // 2. Users (limited to 100 for notification list email lookup)
    const { data: usersData } = useApiQuery(
        () => usersAPI.list(apiKey, 1, 100),
        [apiKey],
        { cacheKey: `users-list-${apiKey}`, staleTime: 60000 }
    );
    const users = useMemo(() => usersData?.users || [], [usersData]);

    // 3. Templates
    const { data: templatesData } = useApiQuery(
        () => templatesAPI.list(apiKey, 100, 0),
        [apiKey],
        { cacheKey: `templates-list-${apiKey}`, staleTime: 60000 }
    );
    const templates = useMemo(() => templatesData?.templates || [], [templatesData]);
    // WhatsApp is Upcoming; never discover remote templates for composition.
    const metaApproved: any[] = [];

    // 4. Workflows
    const { data: workflowsData } = useApiQuery(
        () => loadWorkflowCatalog(apiKey),
        [apiKey],
        { cacheKey: `workflows-list-${apiKey}`, staleTime: 60000 }
    );
    const workflows = useMemo(() => localWorkflows(workflowsData?.workflows, apiKey, appId), [workflowsData, apiKey, appId]);

    // 5. Topics
    const { data: topicsData } = useApiQuery(
        () => topicsAPI.list(apiKey, 100, 0, { ownedOnly: true }),
        [apiKey],
        { cacheKey: `topics-list-${apiKey}`, staleTime: 60000 }
    );
    const topics = useMemo(() => topicsData?.topics || [], [topicsData]);

    // 6. Digest Rules
    const { data: digestData } = useApiQuery(
        () => digestRulesAPI.list(apiKey, 100, 0),
        [apiKey],
        { cacheKey: `digest-rules-list-${apiKey}`, staleTime: 60000 }
    );
    const digestRules = useMemo(() => digestData?.rules || [], [digestData]);

    const refresh = refreshNotifications;
    const quickHistoryScope = useMemo(() => ({ active: true, stop: null as (() => void) | null }), [notificationsCacheKey]);
    const setupQuickHistoryScope = () => {
        quickHistoryScope.active = true;
        return () => {
            quickHistoryScope.active = false;
            quickHistoryScope.stop?.();
            quickHistoryScope.stop = null;
        };
    };
    useEffect(setupQuickHistoryScope, [quickHistoryScope]);
    const advancedHistoryScope = useMemo(() => ({ active: true, stop: null as (() => void) | null }), [notificationsCacheKey]);
    const setupAdvancedHistoryScope = () => {
        advancedHistoryScope.active = true;
        return () => {
            advancedHistoryScope.active = false;
            advancedHistoryScope.stop?.();
            advancedHistoryScope.stop = null;
        };
    };
    useEffect(setupAdvancedHistoryScope, [advancedHistoryScope]);

    const reconcileHistoryList = (revisionBeforeSend: number, sendType: 'Broadcast' | 'Batch CSV') => {
        const current = advancedHistoryScope.active && getApiQueryCacheRevision(notificationsCacheKey) === revisionBeforeSend;
        expireApiQueryCache(`notifs-${apiKey}-`);
        if (!current) return;
        const beforeSend = new Map(notifications.map(record => [record.notification_id, record]));
        let expectedRevision = getApiQueryCacheRevision(notificationsCacheKey);
        advancedHistoryScope.stop = startHistoryRevalidation({
            delays: sendType === 'Batch CSV' ? [500, 1000, 2000, 4000] : undefined,
            read: () => notificationsAPI.list(apiKey, page, pageSize, filters),
            isCurrent: () => advancedHistoryScope.active && getApiQueryCacheRevision(notificationsCacheKey) === expectedRevision,
            apply: result => {
                mutateApiQueryCache<typeof result>(notificationsCacheKey,
                    existing => mergeFetchedHistory(existing, result, beforeSend, filters));
                expectedRevision = getApiQueryCacheRevision(notificationsCacheKey);
            },
            onError: () => toast.warning(`${sendType} accepted, but history could not refresh yet. Use Refresh to check status.`),
        });
    };

    const reconcileAdvancedHistory = (receipts: Partial<Notification>[], revisionBeforeSend: number) => {
        const current = advancedHistoryScope.active && getApiQueryCacheRevision(notificationsCacheKey) === revisionBeforeSend;
        expireApiQueryCache(`notifs-${apiKey}-`);
        const seen = new Set<string>();
        const accepted = receipts.filter(receipt => {
            if (!receipt || typeof receipt.notification_id !== 'string' || !receipt.notification_id || seen.has(receipt.notification_id)) return false;
            seen.add(receipt.notification_id);
            return true;
        });
        if (!current || !accepted.length || page !== 1) return;
        let expectedRevision = getApiQueryCacheRevision(notificationsCacheKey);
        let reportedReadError = false;
        let stopped = false;
        let pendingReceipts = accepted;
        const smallImmediateBatch = accepted.length <= pageSize && !accepted.some(receipt => receipt.scheduled_at);
        const acceptedMatches = new Map<string, boolean>();
        const stop = startHistoryRevalidation({
            delays: smallImmediateBatch ? [500, 1000, 2000, 4000, 8000] : undefined,
            continueWhile: () => pendingReceipts.length > 0,
            read: async () => {
                // Keep reads serial within each pass, including large recipient selections.
                const records: (Notification | null)[] = [];
                const unfinished: Partial<Notification>[] = [];
                for (const receipt of pendingReceipts) {
                    if (stopped || !advancedHistoryScope.active || getApiQueryCacheRevision(notificationsCacheKey) !== expectedRevision) break;
                    try {
                        const stored = await notificationsAPI.get(apiKey, receipt.notification_id!);
                        if (stored.notification_id !== receipt.notification_id
                            || (receipt.user_id !== undefined && (stored.user_id || '') !== receipt.user_id)
                            || (receipt.channel !== undefined && stored.channel !== receipt.channel)) throw new Error('Receipt mismatch');
                        records.push(stored);
                        if (['pending', 'queued', 'processing'].includes(stored.status)) unfinished.push(receipt);
                    } catch {
                        records.push(null);
                        unfinished.push(receipt);
                    }
                }
                pendingReceipts = unfinished;
                return records;
            },
            isCurrent: () => !stopped && advancedHistoryScope.active && getApiQueryCacheRevision(notificationsCacheKey) === expectedRevision,
            apply: records => {
                if (!reportedReadError && records.some(record => record === null)) {
                    reportedReadError = true;
                    toast.warning('Notifications accepted, but some history could not refresh yet. Use Refresh to check status.');
                }
                mutateApiQueryCache<{ notifications: Notification[]; total: number }>(notificationsCacheKey,
                    existing => records.reduce((rows, record) => record ? upsertCreatedHistory(rows, record, page, pageSize, filters, acceptedMatches) : rows, existing));
                expectedRevision = getApiQueryCacheRevision(notificationsCacheKey);
            },
        });
        advancedHistoryScope.stop = () => { stopped = true; stop(); };
    };

    if (!apiKey) {
        return (
            <Card>
                <CardContent className="pt-6">
                    <p className="text-muted-foreground text-sm">API key is required to load notifications. The application may not have loaded correctly.</p>
                </CardContent>
            </Card>
        );
    }
    const [showSendForm, setShowSendForm] = useState(false);
    const { data: billingRates, loading: ratesLoading, error: ratesError } = useApiQuery(
        () => billingAPI.getRates(), [apiKey], { enabled: showSendForm }
    );
    const { usage: billingUsage, billingEnabled, loading: billingLoading } = useBillingState(showSendForm);

    // Notification tab is a send-management view, not an inbox — no unread badge needed.
    useEffect(() => {
        if (onUnreadCount) onUnreadCount(0);
    }, [onUnreadCount]);
    const [formData, setFormData] = useState<NotificationRequest>(createEmptyForm());
    const [selectedTargets, setSelectedTargets] = useState<string[]>([]);
    const [selectedUsers, setSelectedUsers] = useState<string[]>([]);
    const [dataInput, setDataInput] = useState('');
    const [confirmingBroadcast, setConfirmingBroadcast] = useState(false);
    const [isSubmitting, setIsSubmitting] = useState(false);
    const [advSending, setAdvSending] = useState(false);
    const advSendInFlight = useRef(false);
    const [broadcastWorkflowTriggerId, setBroadcastWorkflowTriggerId] = useState('');
    const [broadcastTopicKey, setBroadcastTopicKey] = useState('');
	const broadcastAttempt = useRef<{ body: string; key: string } | null>(null);
	const [broadcastOutcome, setBroadcastOutcome] = useState('');
    // Local blob URLs for WhatsApp media preview
    const [mediaFiles, setMediaFiles] = useState<{ url: string; previewUrl: string; type: string; name: string }[]>([]);

    // Inbox selection & actions state
    const [checkedIds, setSelectedIds] = useState<Set<string>>(new Set());
    // Only the current page can authorize a bulk action. A background refresh
    // can drop a checked row without changing the page or even the row count.
    const selectedIds = useMemo(() => {
        const visible = new Set(notifications.map(item => item.notification_id));
        return new Set([...checkedIds].filter(id => visible.has(id)));
    }, [checkedIds, notifications]);
    useEffect(() => {
        setSelectedIds(new Set());
    }, [notificationsCacheKey]);
    useEffect(() => {
        if (selectedIds.size !== checkedIds.size) setSelectedIds(selectedIds);
    }, [checkedIds, selectedIds]);
    const [detailNotif, setDetailNotif] = useState<Notification | null>(null);
    const [bulkActing, setBulkActing] = useState(false);
    const pageReadInFlight = useRef(false);

    const toggleSelect = (id: string) => {
        setSelectedIds(prev => {
            const next = new Set(prev);
            if (next.has(id)) next.delete(id); else next.add(id);
            return next;
        });
    };

    const toggleSelectAll = () => {
        const list = notifications || [];
        if (list.length === 0 || selectedIds.size === list.length) {
            setSelectedIds(new Set());
        } else {
            setSelectedIds(new Set((notifications || []).map(n => n.notification_id)));
        }
    };

    const handleBulkMarkRead = async () => {
        await handleMarkRowsRead(notifications.filter(item => selectedIds.has(item.notification_id)));
    };

    const handleDetailMarkRead = async () => {
        if (detailNotif) await handleMarkRowsRead([detailNotif]);
    };

    const handleBulkArchive = async () => {
        if (selectedIds.size === 0) return;
        setBulkActing(true);
        try {
            // Group selected notification IDs by user_id (backend requires user_id per call)
            const groups = new Map<string, string[]>();
            for (const id of selectedIds) {
                const notif = notifications.find(n => n.notification_id === id);
                const uid = notif?.user_id || '';
                if (!groups.has(uid)) groups.set(uid, []);
                groups.get(uid)!.push(id);
            }
            await Promise.all(
                Array.from(groups.entries()).map(([userId, ids]) =>
                    notificationsAPI.bulkArchive(apiKey, { notification_ids: ids, user_id: userId })
                )
            );
            toast.success(`${selectedIds.size} notification(s) archived`);
            setSelectedIds(new Set());
            refresh();
        } catch (err) { toast.error(extractErrorMessage(err, 'Failed to archive')); } finally { setBulkActing(false); }
    };

    const handleSnooze = async (notifId: string, hours: number) => {
        const until = new Date(Date.now() + hours * 3600_000).toISOString();
        try {
            await notificationsAPI.snooze(apiKey, notifId, { until });
            toast.success(`Snoozed for ${hours}h`);
            refresh();
        } catch (err) { toast.error(extractErrorMessage(err, 'Failed to snooze')); }
    };

    const handleUnsnooze = async (notifId: string) => {
        try {
            await notificationsAPI.unsnooze(apiKey, notifId);
            toast.success('Notification unsnoozed');
            refresh();
        } catch (err) { toast.error(extractErrorMessage(err, 'Failed to unsnooze')); }
    };

    const handleCancel = async (notifId: string) => {
        try {
            await notificationsAPI.cancel(apiKey, notifId);
            toast.success('Notification cancelled');
            setDetailNotif(null);
            refresh();
        } catch (err) { toast.error(extractErrorMessage(err, 'Failed to cancel')); }
    };

    const handleCancelSelected = async () => {
        if (selectedIds.size === 0) return;
        const ids = Array.from(selectedIds);
        setBulkActing(true);
        try {
            await notificationsAPI.cancelBatch(apiKey, { notification_ids: ids });
            toast.success(`${ids.length} notification(s) cancelled`);
            setSelectedIds(new Set());
            setDetailNotif(null);
            refresh();
        } catch (err) { toast.error(extractErrorMessage(err, 'Failed to cancel')); }
        finally { setBulkActing(false); }
    };

    const handleMarkPageRead = async () => {
        await handleMarkRowsRead(notifications);
    };

    const handleMarkRowsRead = async (items: Notification[]) => {
        if (pageReadInFlight.current || bulkActing) return;
        const groups = new Map<string, string[]>();
        for (const item of items) {
            if (!item.user_id || (item.status !== 'sent' && item.status !== 'delivered')) continue;
            if (!groups.has(item.user_id)) groups.set(item.user_id, []);
            groups.get(item.user_id)!.push(item.notification_id);
        }
        if (groups.size === 0) return;
        pageReadInFlight.current = true;
        setBulkActing(true);
        try {
            const entries = Array.from(groups.entries());
            const outcomes = await Promise.allSettled(entries.map(async ([userId, ids]) => {
                await notificationsAPI.markRead(apiKey, { user_id: userId, notification_ids: ids });
                // HTTP success may include IDs skipped because their state changed.
                // Confirm each record before changing local history or reporting it.
                return Promise.allSettled(ids.map(async id => {
                    const current = await notificationsAPI.get(apiKey, id);
                    if (current.notification_id !== id || current.user_id !== userId || current.status !== 'read') {
                        throw new Error('Read status could not be confirmed');
                    }
                    return id;
                }));
            }));
            const confirmed = new Set(outcomes.flatMap(result =>
                result.status === 'fulfilled' ? result.value.flatMap(read => read.status === 'fulfilled' ? [read.value] : []) : []
            ));
            if (confirmed.size > 0) {
                // Keep acknowledged writes visible while search catches up.
                let remainingTotal: number | undefined;
                mutateApiQueryCache<{ notifications: Notification[]; total: number }>(notificationsCacheKey, current => {
                    if (!current) return current;
                    const rows = current.notifications.map(item => confirmed.has(item.notification_id) ? { ...item, status: 'read' } : item);
                    const visible = rows.filter(item => !filters.status || filters.status === 'all' || item.status === filters.status);
                    remainingTotal = Math.max(0, current.total - (rows.length - visible.length));
                    return { ...current, notifications: visible, total: remainingTotal };
                });
                expireApiQueryCache(`notifs-${apiKey}-`);
                if (remainingTotal !== undefined) {
                    const lastPage = Math.max(1, Math.ceil(remainingTotal / pageSize));
                    setPage(current => current === page ? Math.min(current, lastPage) : current);
                }
                setSelectedIds(current => new Set([...current].filter(id => !confirmed.has(id))));
                setDetailNotif(current => current && confirmed.has(current.notification_id) ? { ...current, status: 'read' } : current);
            }
            if (confirmed.size !== entries.reduce((total, [, ids]) => total + ids.length, 0)) {
                toast.error('Some read statuses could not be confirmed. Refresh to check the latest history.');
            } else {
                toast.success(`${confirmed.size} notification(s) marked as read`);
            }
        } catch (err) { toast.error(extractErrorMessage(err, 'Failed to mark notifications as read')); }
        finally { pageReadInFlight.current = false; setBulkActing(false); }
    };

    // Batch send state
    const [showBatchSend, setShowBatchSend] = useState(false);
    const batchDialogOpener = useRef<HTMLElement | null>(null);
    const handleBatchOpenAutoFocus = () => {
        const active = document.activeElement;
        batchDialogOpener.current = active instanceof HTMLElement && active !== document.body ? active : null;
    };
    const handleBatchCloseAutoFocus = (event: Event) => {
        const opener = batchDialogOpener.current;
        batchDialogOpener.current = null;
        if (opener?.isConnected) {
            event.preventDefault();
            opener.focus();
        }
    };
    const [batchCsv, setBatchCsv] = useState<{ file: File; rows: any[] } | null>(null);
    const batchCsvFile = batchCsv?.file;
    const restoreBatchInput = useRef(false);
    const batchInputRef = useRef<HTMLInputElement>(null);
    useEffect(() => {
        if (!batchCsvFile && restoreBatchInput.current) {
            restoreBatchInput.current = false;
            batchInputRef.current?.focus();
        }
    }, [batchCsvFile]);
    const batchRows = batchCsv?.rows ?? [];
    const [batchSending, setBatchSending] = useState(false);
    const [batchOutcome, setBatchOutcome] = useState<{ sent: number; total: number; rejectedRows: number[] } | null>(null);
    const batchSendInFlight = useRef(false);
    const [dragActive, setDragActive] = useState(false);

    const handleBatchOpenChange = (open: boolean) => {
        setShowBatchSend(open);
        if (!open) {
            setBatchCsv(null);
            setDragActive(false);
        }
    };

    const downloadSampleCSV = () => {
        const headers = ['user_id', 'channel', 'template_id', 'title', 'body', 'priority', 'name'];
        const sampleRows = [
            ['user-uuid-123', 'email', 'template-uuid-456', '', '', 'normal', 'Alice'],
            ['user-uuid-789', 'email', '', 'Direct Message', 'Hello there!', 'high', '']
        ];
        const csvContent = [headers, ...sampleRows].map(r => r.join(',')).join('\n');
        const blob = new Blob([csvContent], { type: 'text/csv' });
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = 'freerange_batch_sample.csv';
        a.click();
        window.URL.revokeObjectURL(url);
    };

    const handleFile = (file: File) => {
        if (!file.name.endsWith('.csv')) {
            toast.error('Please upload a valid CSV file');
            return;
        }
        const selection = { file, rows: [] };
        setBatchCsv(selection);
        Papa.parse(file, {
            header: true,
            skipEmptyLines: true,
            complete: (results) => {
                setBatchCsv(current => current === selection ? { file, rows: results.data } : current);
            }
        });
    };

    const onDrop = (e: React.DragEvent) => {
        e.preventDefault();
        setDragActive(false);
        if (e.dataTransfer.files && e.dataTransfer.files[0]) {
            handleFile(e.dataTransfer.files[0]);
        }
    };

    const handleBatchSend = async () => {
        if (batchSendInFlight.current || batchSending) return;
        const rowsToProcess = batchRows.length > 0 ? batchRows : [];
        if (rowsToProcess.length === 0) {
            toast.error('No data to send');
            return;
        }

        advancedHistoryScope.stop?.();
        advancedHistoryScope.stop = null;
        const historyRevisionBeforeSend = getApiQueryCacheRevision(notificationsCacheKey);
        batchSendInFlight.current = true;
        setBatchSending(true);
        try {
            const notifications = rowsToProcess.map((row) => {
                const { user_id, channel, template_id, title, body, priority, scheduled_at, ...customData } = row;
                // CSVs with mixed line endings can retain whitespace in fields that the API matches exactly.
                return {
                    user_id: user_id?.trim() || '',
                    channel: channel?.trim() || 'email',
                    priority: priority?.trim() || 'normal',
                    template_id: template_id?.trim() || '',
                    title: title || undefined,
                    body: body || undefined,
                    scheduled_at: scheduled_at?.trim() || undefined,
                    data: Object.keys(customData).length > 0 ? customData : undefined,
                };
            });

            const result = await notificationsAPI.sendBatch(apiKey, { notifications });
            if (result.sent === result.total) {
                setBatchOutcome(null);
                toast.success(`Batch of ${result.sent} notification(s) accepted. Check delivery status in history.`);
            } else {
                // The server returns one item per submitted row in submission order. An
                // incomplete receipt cannot reliably identify individual rejected rows.
                const rejectedRows: number[] = [];
                const items: (Pick<Notification, 'status'> | null)[] = Array.isArray(result.items) ? result.items : [];
                if (items.length === notifications.length && result.total === notifications.length) {
                    items.forEach((item, index) => {
                        if (item?.status === 'failed') rejectedRows.push(index + 1);
                    });
                }
                setBatchOutcome({
                    sent: result.sent,
                    total: result.total,
                    rejectedRows: rejectedRows.length === result.total - result.sent ? rejectedRows : [],
                });
                toast.warning(`${result.sent} of ${result.total} accepted. Some rows were not accepted.`);
            }
            handleBatchOpenChange(false);
            // Read the history page as a whole. Large CSVs can contain more
            // receipts than the page displays, and rejected rows may be absent.
            if (result.sent > 0) reconcileHistoryList(historyRevisionBeforeSend, 'Batch CSV');
        } catch (err: any) {
            toast.error(extractErrorMessage(err, 'Batch send failed'));
        } finally {
            batchSendInFlight.current = false;
            setBatchSending(false);
        }
    };

    // Recurrence presets → cron expressions
    const recurrencePresets: { label: string; value: string; cron: string }[] = [
        { label: 'Every hour', value: 'hourly', cron: '0 * * * *' },
        { label: 'Every 6 hours', value: 'every_6h', cron: '0 */6 * * *' },
        { label: 'Every 12 hours', value: 'every_12h', cron: '0 */12 * * *' },
        { label: 'Daily', value: 'daily', cron: '0 9 * * *' },
        { label: 'Weekly', value: 'weekly', cron: '0 9 * * 1' },
        { label: 'Twice monthly (1st and 15th)', value: 'biweekly', cron: '0 9 1,15 * *' },
        { label: 'Monthly', value: 'monthly', cron: '0 9 1 * *' },
    ];

    // Schedule toggle states
    const [quickScheduleEnabled, setQuickScheduleEnabled] = useState(false);
    const [advScheduleEnabled, setAdvScheduleEnabled] = useState(false);
    const [broadcastScheduleEnabled, setBroadcastScheduleEnabled] = useState(false);
    const [scheduleTimezone, setScheduleTimezone] = useState(() => Intl.DateTimeFormat().resolvedOptions().timeZone);
    // Each send mode owns its timing even when the template and content are shared.
    const [bulkTimezone, setBulkTimezone] = useState(() => Intl.DateTimeFormat().resolvedOptions().timeZone);
    const [broadcastTimezone, setBroadcastTimezone] = useState(() => Intl.DateTimeFormat().resolvedOptions().timeZone);
    const [broadcastScheduledAt, setBroadcastScheduledAt] = useState<string>();
    const [advRecurrenceEnabled, setAdvRecurrenceEnabled] = useState(false);
    const [advRecurrencePreset, setAdvRecurrencePreset] = useState('');

    // Quick-Send state
    const [quickTo, setQuickTo] = useState('');
    const [quickToManual, setQuickToManual] = useState(false);
    const [quickTemplateId, setQuickTemplateId] = useState('');
    const quickVariableId = React.useId();
    const [quickBlankReview, setQuickBlankReview] = useState<string[]>([]);
    const [quickData, setQuickData] = useState<Record<string, string>>({});
    const [quickSending, setQuickSending] = useState(false);
    const quickSendInFlight = useRef(false);
    const [quickPriority, setQuickPriority] = useState<string>('normal');
    const [quickScheduledAt, setQuickScheduledAt] = useState<string>('');
    const [quickDigestRuleId, setQuickDigestRuleId] = useState<string>('');
    // Stores the NAME of a registered webhook provider (e.g. "Slack Alerts"),
    // not the URL. The backend resolves the name to the matching custom
    // provider and dispatches via that provider's channel-specific renderer.
    // Sending a raw URL would route through the generic webhook provider and
    // post FRN's envelope shape — which Slack/Discord/Teams reject.
    const [quickWebhookOverride, setQuickWebhookTarget] = useState<string>('');
    const [quickRichContent, setQuickRichContent] = useState<RichContentData>(emptyRichContent());
    const quickRichContentEpoch = useRef(0);
    const quickRichContentDraft = quickRichContentEpoch.current;
    const handleQuickRichContentChange = (next: RichContentData) => {
        // An upload may finish after this draft was sent, before its editor
        // unmounts. Only callbacks captured by the current draft may update it.
        if (quickRichContentDraft === quickRichContentEpoch.current) {
            setQuickRichContent(next);
        }
    };
    const [quickMedia, setQuickMedia] = useState<{ url: string; previewUrl: string; type: string; name: string } | null>(null);
    const [slidePreview, setSlidePreview] = useState<{ templateId: string; templateName: string; channel: string } | null>(null);
    const [previewSource, setPreviewSource] = useState<PreviewSource | null>(null);
    const [activePreviews, setActivePreviews] = useState<Record<string, { data: string; rendered: string; loading: boolean }>>({});
    const [advDigestRuleId, setAdvDigestRuleId] = useState<string>('');
    const [advRichContent, setAdvRichContent] = useState<RichContentData>(emptyRichContent());
    const advRichContentEpoch = useRef(0);
    const advRichContentDraft = advRichContentEpoch.current;
    const handleAdvRichContentChange = (next: RichContentData) => {
        if (advRichContentDraft === advRichContentEpoch.current) {
            setAdvRichContent(next);
        }
    };
    const resetAdvRichContent = () => {
        advRichContentEpoch.current += 1;
        setAdvRichContent(emptyRichContent());
    };
    const [broadcastDigestRuleId, setBroadcastDigestRuleId] = useState<string>('');

    // ── Free-form WhatsApp state ──
    const [quickFreeformBody, setQuickFreeformBody] = useState('');
    const [quickFreeformTitle, setQuickFreeformTitle] = useState('');
    const isFreeformWhatsApp = quickTemplateId === 'freeform:whatsapp';

    // Filtered templates by channel
    const filteredTemplates = useMemo(() => (templates || []).filter(t => t.channel === formData.channel), [templates, formData.channel]);

    // Helper: check if a template selection is a Meta WhatsApp Template
    const isMetaSelection = (id: string) => id.startsWith('meta:');
    const extractMetaName = (id: string) => id.slice('meta:'.length);
    const findMetaTemplate = (id: string) => metaApproved.find((t: any) => t.name === extractMetaName(id));

    const extractVariablesFromMetaTemplate = (template: any) => {
        if (!template || !template.components) return [];
        const varsSet = new Set<string>();
        const regex = /\{\{(\d+)\}\}/g;
        template.components.forEach((comp: any) => {
            if (comp.text) {
                let match;
                while ((match = regex.exec(comp.text)) !== null) {
                    varsSet.add(match[1]);
                }
            }
        });
        return Array.from(varsSet).sort((a, b) => Number(a) - Number(b));
    };

    const getMetaTemplateBody = (template: any): string => {
        if (!template || !template.components) return '';
        const bodyComp = template.components.find((c: any) => c.type === 'BODY' || c.type === 'body');
        return bodyComp?.text || '';
    };

    const buildMetaWhatsappTemplateData = (name: string, lang: string, variables: string[], values: Record<string, string>) => {
        const parameters = variables.map(v => ({
            type: 'text',
            text: values[v] || ''
        }));
        const components = parameters.length > 0 ? [
            {
                type: 'body',
                parameters: parameters
            }
        ] : [];
        return {
            whatsapp_template: {
                name: name,
                language: lang || 'en_US',
                components: components
            }
        };
    };

    const mergeMetaData = (
        customData: Record<string, unknown>,
        metaPayload: Record<string, unknown> | null
    ): Record<string, unknown> => {
        if (!metaPayload) {
            return { ...customData };
        }
        const { whatsapp_template: _wt, ...rest } = customData;
        return { ...rest, ...metaPayload };
    };

    function metaVariablesIncompleteMessage(
        template: any,
        vars: Record<string, string>
    ): string | null {
        const keys = extractVariablesFromMetaTemplate(template);
        for (const k of keys) {
            if (String(vars[k] ?? '').trim() === '') {
                return `Fill every WhatsApp template variable. Missing value for {{${k}}}.`;
            }
        }
        return null;
    }

    // Selected Meta template (memoised) — used to drive variable inputs and preview
    const quickSelectedMetaTemplate = useMemo(() => {
        if (!isMetaSelection(quickTemplateId)) return undefined;
        return findMetaTemplate(quickTemplateId);
    }, [quickTemplateId, metaApproved]);

    // Ordered list of Meta variable keys for the selected template
    const quickMetaVariableKeys = useMemo<string[]>(() => {
        return extractVariablesFromMetaTemplate(quickSelectedMetaTemplate);
    }, [quickSelectedMetaTemplate]);

    const [quickMetaPreviewOpen, setQuickMetaPreviewOpen] = useState(false);

    const [formMetaVars, setFormMetaVars] = useState<Record<string, string>>({});
    const [formMetaPreviewOpen, setFormMetaPreviewOpen] = useState(false);

    const formSelectedMetaTemplate = useMemo(() => {
        if (!isMetaSelection(formData.template_id || '')) return undefined;
        return findMetaTemplate(formData.template_id!);
    }, [formData.template_id, metaApproved]);

    const formMetaVariableKeys = useMemo<string[]>(() => {
        return extractVariablesFromMetaTemplate(formSelectedMetaTemplate);
    }, [formSelectedMetaTemplate]);

    // directly at send time — no helper needed.

    // Channels that deliver to an endpoint, not a user — recipient is irrelevant.
    const WEBHOOK_LIKE_CHANNELS = ['webhook', 'discord', 'slack', 'teams'];

    // Channels whose providers can carry binary attachments. SMS, in-app and SSE
    // cannot — the worker's AttachmentResolver rejects them with
    // ErrChannelUnsupportedAttachment. Keep this list in sync with the backend
    // capability matrix in documents/FILE_ATTACHMENTS_GUIDE.md.
    const ATTACHMENT_CAPABLE_CHANNELS = ['email', 'push', 'whatsapp', 'webhook', 'discord', 'slack', 'teams'];

    const workflowSendWarning = !formData.workflow_trigger_id ? ''
        : WEBHOOK_LIKE_CHANNELS.includes(formData.channel)
            ? 'Webhook sends cannot start a workflow. Choose None under Trigger workflow after send.'
            : advScheduleEnabled || advRecurrenceEnabled || formData.scheduled_at || formData.recurrence
                ? 'This workflow starts immediately. Remove it or turn off scheduling and repeat.'
                : (selectedUsers.length || (formData.user_id ? 1 : 0)) !== 1
                    ? 'To start a workflow, select exactly one subscriber. For multiple subscribers, choose None or use Broadcast.'
                    : '';

    const broadcastBlocked = formData.channel === 'webhook'
        || (!broadcastWorkflowTriggerId && !formData.template_id)
        || (broadcastScheduleEnabled && !!broadcastWorkflowTriggerId);
    const broadcastAudience = broadcastTopicKey
        ? `subscribers of topic “${broadcastTopicKey}”`
        : 'all users in this application';

    // Quick-Send: detect variables from selected template
    const quickSelectedTemplate = useMemo(() => templates.find(t => t.id === quickTemplateId), [templates, quickTemplateId]);
    // A legacy template may name an application webhook outside the provider list.
    // An explicit choice, however, must still be listed when we send.
    const quickWebhookTarget = quickWebhookOverride || quickSelectedTemplate?.webhook_target || '';
    const listedQuickTarget = quickWebhookTarget && webhooks && Object.prototype.hasOwnProperty.call(webhooks, quickWebhookTarget)
        ? quickWebhookTarget : '';
    const unavailableOverride = !!quickWebhookOverride && !listedQuickTarget;
    const quickSelectedTemplateIsLinked = !!(appId && quickSelectedTemplate && quickSelectedTemplate.app_id !== appId);
    const isQuickWebhookLike = quickSelectedTemplate ? WEBHOOK_LIKE_CHANNELS.includes(quickSelectedTemplate.channel) : false;
    const quickVariables = useMemo(() => {
        const vars = quickSelectedTemplate?.variables || [];
        return quickSelectedTemplate?.body ? sortVariablesByAppearance(vars, quickSelectedTemplate.body) : vars;
    }, [quickSelectedTemplate]);

    // Advanced/Broadcast: detect variables from selected template
    const formSelectedTemplate = useMemo(() => templates.find(t => t.id === formData.template_id), [templates, formData.template_id]);
    const formVariables = useMemo(() => {
        const vars = formSelectedTemplate?.variables || [];
        return formSelectedTemplate?.body ? sortVariablesByAppearance(vars, formSelectedTemplate.body) : vars;
    }, [formSelectedTemplate]);
    const parsedFormData = useMemo(() => {
        const parsed = parseCustomData(dataInput);
        if (!parsed || typeof parsed !== 'object') return {} as Record<string, string>;
        const next: Record<string, string> = {};
        for (const [k, v] of Object.entries(parsed)) next[k] = v == null ? '' : String(v);
        return next;
    }, [dataInput]);

    // Helper: get sample_data from template metadata.
    // Only primitive values (string/number/boolean) become template variables.
    // Object/array values (e.g. rich-content fields like `actions`, `fields`,
    // `style`) belong on dedicated request fields, not in the template-variable
    // map — coercing them to strings produces useless "[object Object]" output.
    //
    // Routing keys (`webhook_target`, `webhook_url`) are NEVER template variables.
    // They are dispatch directives the backend reads from `data` to resolve a
    // custom provider — and `webhook_target` overrides any explicit `webhook_url`
    // the user types into the dedicated URL field. Auto-populating them from the
    // template's `sample_data` causes silent misrouting (e.g. the user pastes a
    // Slack URL but the message lands in Discord because the seeded sample_data
    // pinned `webhook_target: "Discord Alerts"`). Strip them here.
    const ROUTING_KEYS = new Set(['webhook_target', 'webhook_url']);
    const getSampleData = (template: Template | undefined): Record<string, string> => {
        if (!template?.metadata?.sample_data) return {};
        const sd = template.metadata.sample_data;
        const result: Record<string, string> = {};
        for (const [k, v] of Object.entries(sd)) {
            if (v == null) continue;
            if (ROUTING_KEYS.has(k)) continue;
            const t = typeof v;
            if (t === 'string' || t === 'number' || t === 'boolean') {
                result[k] = String(v);
            }
        }
        return result;
    };

    const updateFormDataVariable = useCallback((variable: string, value: string) => {
        setDataInput((prev) => {
            const current = parseCustomData(prev);
            const next: Record<string, string> = current && typeof current === 'object'
                ? Object.fromEntries(Object.entries(current).map(([k, v]) => [k, v == null ? '' : String(v)]))
                : {};
            next[variable] = value;
            return JSON.stringify(next, null, 2);
        });
    }, []);

    const removeFormDataVariable = useCallback((variable: string) => {
        setDataInput((prev) => {
            const current = parseCustomData(prev);
            const next: Record<string, string> = current && typeof current === 'object'
                ? Object.fromEntries(Object.entries(current).map(([k, v]) => [k, v == null ? '' : String(v)]))
                : {};
            delete next[variable];
            return Object.keys(next).length > 0 ? JSON.stringify(next, null, 2) : '';
        });
    }, []);

    const handleFormMediaUpload = useCallback(async (files: File[]) => {
        if (files.length === 0) return;

        const remainingLimit = 5 - mediaFiles.length;
        const filesToUpload = files.slice(0, remainingLimit);

        if (files.length > remainingLimit) {
            toast.warning(`Only ${remainingLimit} more file(s) can be added.`);
        }

        for (const file of filesToUpload) {
            if (file.size > 16 * 1024 * 1024) {
                toast.error(`${file.name} is too large (max 16 MB)`);
                continue;
            }

            const localUrl = URL.createObjectURL(file);
            try {
                toast.info(`Uploading ${file.name}...`);
                const result = await mediaAPI.upload(apiKey, file);
                setMediaFiles((prev) => {
                    const next = [...prev, {
                        url: result.url,
                        previewUrl: localUrl,
                        type: file.type,
                        name: file.name,
                    }];
                    if (next.length === 1) {
                        setFormData((fd) => ({ ...fd, media_url: result.url } as any));
                        updateFormDataVariable('media_url', result.url);
                    }
                    return next;
                });
            } catch (err) {
                URL.revokeObjectURL(localUrl);
                toast.error(`Upload failed for ${file.name}: ` + extractErrorMessage(err));
            }
        }

        toast.success('Upload complete');
    }, [apiKey, mediaFiles.length, updateFormDataVariable]);

    const removeFormMediaAt = useCallback((idx: number) => {
        const target = mediaFiles[idx];
        if (target?.previewUrl) URL.revokeObjectURL(target.previewUrl);
        const newFiles = mediaFiles.filter((_, i) => i !== idx);
        setMediaFiles(newFiles);
        const primary = newFiles.length > 0 ? newFiles[0].url : '';
        setFormData((prev) => ({ ...prev, media_url: primary } as any));
        if (primary) updateFormDataVariable('media_url', primary);
        else removeFormDataVariable('media_url');
    }, [mediaFiles, removeFormDataVariable, updateFormDataVariable]);

    const clearFormMedia = useCallback(() => {
        mediaFiles.forEach((m) => {
            if (m.previewUrl) URL.revokeObjectURL(m.previewUrl);
        });
        setMediaFiles([]);
        setFormData((prev) => ({ ...prev, media_url: '' } as any));
        removeFormDataVariable('media_url');
    }, [mediaFiles, removeFormDataVariable]);

    const updatePreviewVariable = useCallback((templateId: string, variable: string, value: string) => {
        setActivePreviews((prev) => {
            const currentData = prev[templateId]?.data || '{}';
            try {
                const parsed = JSON.parse(currentData) as Record<string, string>;
                const next = { ...parsed, [variable]: value };
                const serialized = JSON.stringify(next, null, 2);

                if (previewSource === 'quick') {
                    setQuickData(next);
                } else if (previewSource === 'advanced' || previewSource === 'broadcast') {
                    setDataInput(serialized);
                }

                return {
                    ...prev,
                    [templateId]: {
                        ...(prev[templateId] || { rendered: '', loading: false }),
                        data: serialized,
                    },
                };
            } catch {
                return prev;
            }
        });
    }, [previewSource]);

    // Keep delivery context outside rendered template data, including on re-render.
    const describePreviewAudience = () => {
        if (!previewSource) return undefined;
        if (previewSource === 'broadcast') return `Audience: ${broadcastAudience}`;
        const quick = previewSource === 'quick';
        if (quick ? isQuickWebhookLike : WEBHOOK_LIKE_CHANNELS.includes(formData.channel)) {
            const count = quick
                ? (quickWebhookTarget && !unavailableOverride ? 1 : 0)
                : selectedTargets.length || (formSelectedTemplate?.webhook_target ? 1 : 0);
            return count ? `${count} webhook endpoint${count === 1 ? '' : 's'} selected` : 'No webhook endpoint selected';
        }
        if (!quick && selectedUsers.length > 1) return `${selectedUsers.length} subscribers selected`;
        const target = quick ? quickTo.trim() : selectedUsers[0] || formData.user_id;
        if (!target) return 'No recipient selected';
        const user = quick && quickToManual ? undefined : users.find(u => u.user_id === target);
        const recipient = user?.full_name
            ? `${user.full_name}\n${user.email || target}`
            : user?.email || target;
        return `To: ${recipient}`;
    };

    const renderTemplatePreview = useCallback(async (template: Template, data: Record<string, any>, source: PreviewSource) => {
        const templateId = template.id;
        const serialized = JSON.stringify(data || {}, null, 2);

        setPreviewSource(source);
        setSlidePreview({
            templateId,
            templateName: template.name,
            channel: template.channel,
        });

        setActivePreviews((prev) => ({
            ...prev,
            [templateId]: {
                ...(prev[templateId] || { rendered: '', loading: false }),
                data: serialized,
                loading: true,
            },
        }));

        try {
            const res = await templatesAPI.render(apiKey, templateId, {
                data: data || {},
                editable: template.channel === 'email',
            });
            setActivePreviews((prev) => ({
                ...prev,
                [templateId]: {
                    ...(prev[templateId] || { rendered: '', loading: false }),
                    data: prev[templateId]?.data ?? serialized,
                    rendered: res.rendered_body || '',
                    loading: false,
                },
            }));
        } catch (err) {
            toast.error(extractErrorMessage(err, 'Failed to render preview'));
            setActivePreviews((prev) => ({
                ...prev,
                [templateId]: {
                    ...(prev[templateId] || { rendered: '', loading: false }),
                    data: prev[templateId]?.data ?? serialized,
                    loading: false,
                },
            }));
        }
    }, [apiKey]);

    const handleRenderPreview = useCallback(async (templateId: string) => {
        const template = templates.find((t) => t.id === templateId);
        const preview = activePreviews[templateId];
        if (!template || !preview) return;

        let parsedData: Record<string, any> = {};
        try {
            parsedData = JSON.parse(preview.data || '{}');
        } catch {
            toast.error('Invalid preview JSON data');
            return;
        }

        await renderTemplatePreview(template, parsedData, previewSource || 'quick');
    }, [templates, activePreviews, previewSource, renderTemplatePreview]);

    const renderQuickPreview = useCallback(async () => {
        if (!quickSelectedTemplate) return;
        await renderTemplatePreview(
            quickSelectedTemplate,
            Object.keys(quickData).length > 0 ? quickData : {},
            'quick',
        );
    }, [quickSelectedTemplate, quickData, renderTemplatePreview]);

    const renderSendPreview = useCallback(async (context: 'advanced' | 'broadcast') => {
        if (!formSelectedTemplate?.id) {
            toast.error('Select a template to preview');
            return;
        }

        const customData = parseCustomData(dataInput);
        if (customData === null) {
            toast.error('Invalid JSON in custom data');
            return;
        }

        await renderTemplatePreview(formSelectedTemplate, customData || {}, context);
    }, [formSelectedTemplate, dataInput, renderTemplatePreview]);

    const { user } = useAuth();
    const [isVerifyDialogOpen, setIsVerifyDialogOpen] = useState(false);

    // Customer SMS follows the application's owner policy for every credential source.
    const checkVerificationAndBlock = useCallback((channel: string) => {
        if (channel === 'whatsapp') {
            toast.error('WhatsApp is upcoming and unavailable for this release.');
            return true;
        }
        if (channel === 'sms' && ownerPhoneVerified !== true) {
            if (ownerPhoneVerified === undefined || !ownerUserId) {
                toast.error('Application owner verification status is unavailable. Reload the application before sending SMS.');
            } else if (user?.user_id === ownerUserId) {
                setIsVerifyDialogOpen(true);
            } else {
                toast.error('Ask the application owner to verify their phone before sending SMS.');
            }
            return true;
        }
        return false;
    }, [user, ownerPhoneVerified, ownerUserId]);

    const handleQuickSend = async (allowBlanks = false) => {
        if (quickSendInFlight.current) return;
        const isFreeform = isFreeformWhatsApp;
        const isMetaCheck = !isFreeform && isMetaSelection(quickTemplateId);
        const selTpl = (isMetaCheck || isFreeform) ? undefined : templates.find(t => t.id === quickTemplateId);
        const isWebhookLike = selTpl ? WEBHOOK_LIKE_CHANNELS.includes(selTpl.channel) : false;
        if (!quickTemplateId || (!isWebhookLike && !isFreeform && !quickTo)) return;
        if (isFreeform && !quickTo) return;
        if (isFreeform && !quickFreeformBody.trim()) {
            toast.error('Message body is required for free-form WhatsApp messages.');
            return;
        }
        const isMeta = isMetaCheck;
        const selectedTemplate = (isMeta || isFreeform) ? undefined : templates.find(t => t.id === quickTemplateId);
        const channel = (isMeta || isFreeform) ? 'whatsapp' : (selectedTemplate?.channel || 'email');
        if (checkVerificationAndBlock(channel)) return;

        // Webhook routing: MUST resolve a destination endpoint. If the template
        // already pins a webhook_target, use it as the default; otherwise the user
        // must select one in the UI.
        const resolvedQuickWebhookTarget =
            channel === 'webhook'
                ? (quickWebhookTarget || selectedTemplate?.webhook_target || '')
                : '';
        if (channel === 'webhook' && (!resolvedQuickWebhookTarget || unavailableOverride)) {
            toast.error('Select a webhook endpoint before sending.');
            return;
        }

        if (quickScheduleEnabled && !quickScheduledAt) {
            toast.error('Choose a send time before scheduling.');
            return;
        }
        const scheduledAt = quickScheduledAt ? scheduleToISO(quickScheduledAt, scheduleTimezone) : undefined;
        if (quickScheduledAt && (!scheduledAt || !Number.isFinite(new Date(scheduledAt).getTime()))) {
            toast.error('Scheduled time must be a valid date and time.');
            return;
        }
        if (scheduledAt && new Date(scheduledAt) <= new Date()) {
            toast.error('Scheduled time must be in the future.');
            return;
        }

        // Legacy templates may intentionally leave fields for defaults or conditional sections.
        const blanks = selectedTemplate?.variables?.filter(key =>
            !Object.prototype.hasOwnProperty.call(quickData, key) || !String(quickData[key] ?? '').trim());
        if (blanks?.length && !allowBlanks) {
            setQuickBlankReview(blanks);
            return;
        }

        quickHistoryScope.stop?.();
        quickHistoryScope.stop = null;
        const historyRevisionBeforeSend = getApiQueryCacheRevision(notificationsCacheKey);
        quickSendInFlight.current = true;
        setQuickSending(true);
        try {
            const selectedDigestRule = quickDigestRuleId && !quickSelectedTemplateIsLinked ? digestRules.find(r => r.id === quickDigestRuleId) : null;

            const metaTpl = isMeta ? findMetaTemplate(quickTemplateId) : undefined;
            if (isMeta && metaTpl) {
                const vErr = metaVariablesIncompleteMessage(metaTpl, quickData);
                if (vErr) {
                    toast.error(vErr);
                    setQuickSending(false);
                    return;
                }
            }

            const sendData = isMeta && metaTpl
                    ? buildMetaWhatsappTemplateData(
                        metaTpl.name,
                        metaTpl.language || 'en_US',
                        extractVariablesFromMetaTemplate(metaTpl),
                        quickData
                    )
                    : isFreeform
                        ? (quickMedia ? { media_url: quickMedia.url } : undefined)
                        : (() => {
                            // Strip routing keys — they belong on dedicated top-level
                            // request fields (`webhook_url`, `webhook_target`), never
                            // in template `data`. Leaving `webhook_target` in `data`
                            // causes the worker to resolve it as a custom provider
                            // and override the explicit `webhook_url`, silently
                            // misrouting (Slack URL → Discord, etc.).
                            const cleaned: Record<string, unknown> = {};
                            for (const [k, v] of Object.entries(quickData)) {
                                if (k === 'webhook_target' || k === 'webhook_url') continue;
                                cleaned[k] = v;
                            }
                            return Object.keys(cleaned).length > 0 ? cleaned : undefined;
                        })();

            const templateReference = quickSelectedTemplateIsLinked ? quickTemplateId : (selectedTemplate?.name || quickTemplateId);
            const accepted = await quickSendAPI.send(apiKey, {
                to: isWebhookLike ? '' : quickTo,
                template: (isMeta || isFreeform) ? undefined : templateReference,
                channel: (isMeta || isFreeform) ? 'whatsapp' : undefined,
                subject: isFreeform && quickFreeformTitle ? quickFreeformTitle : undefined,
                body: isFreeform ? quickFreeformBody : undefined,
                data: sendData,
                priority: quickPriority as any,
                scheduled_at: scheduledAt,
                digest_key: selectedDigestRule?.digest_key,
                webhook_target: channel === 'webhook' ? resolvedQuickWebhookTarget : undefined,
                // Rich webhook content as top-level fields (backend DTO contract).
                ...(!isRichContentEmpty(quickRichContent) ? richContentToPayload(quickRichContent) : {}),
            });
            toast.success('Notification accepted. Check delivery status in history.');
            setQuickTo('');
            setQuickTemplateId('');
            setQuickData({});
            quickRichContentEpoch.current += 1;
            setQuickRichContent(emptyRichContent());
            setQuickPriority('normal');
            setQuickScheduledAt('');
            setQuickScheduleEnabled(false);
            setQuickDigestRuleId('');
            setQuickWebhookTarget('');
            setQuickFreeformBody('');
            setQuickFreeformTitle('');
            setQuickMetaPreviewOpen(false);
            if (quickMedia?.previewUrl) {
                URL.revokeObjectURL(quickMedia.previewUrl);
            }
            setQuickMedia(null);
            const canRevalidate = quickHistoryScope.active && getApiQueryCacheRevision(notificationsCacheKey) === historyRevisionBeforeSend;
            expireApiQueryCache(`notifs-${apiKey}-`);
            if (canRevalidate && accepted?.notification_id) {
                let expectedRevision = getApiQueryCacheRevision(notificationsCacheKey);
                quickHistoryScope.stop = startHistoryRevalidation({
                    delays: scheduledAt || selectedDigestRule ? undefined : [500, 1000, 2000, 4000, 8000],
                    continueWhile: stored => ['pending', 'queued', 'processing'].includes(stored.status),
                    read: async () => {
                        const stored = await notificationsAPI.get(apiKey, accepted.notification_id);
                        if (stored.notification_id !== accepted.notification_id
                            || (accepted.user_id !== undefined && (stored.user_id || '') !== accepted.user_id)
                            || (accepted.channel !== undefined && stored.channel !== accepted.channel)) {
                            throw new Error('Created notification readback did not match its receipt');
                        }
                        return stored;
                    },
                    isCurrent: () => quickHistoryScope.active && getApiQueryCacheRevision(notificationsCacheKey) === expectedRevision,
                    apply: result => {
                        mutateApiQueryCache<{ notifications: Notification[]; total: number }>(notificationsCacheKey,
                            current => upsertCreatedHistory(current, result, page, pageSize, filters));
                        expectedRevision = getApiQueryCacheRevision(notificationsCacheKey);
                    },
                    onError: () => toast.warning('Notification accepted, but history could not refresh yet. Use Refresh to check status.'),
                });
            }
        } catch (error) {
            const msg = extractErrorMessage(error, 'Quick-send failed');
            if (msg.includes('phone_verification_required')) {
                toast.error(`${channel === 'whatsapp' ? 'WhatsApp' : 'SMS'} failed: The application owner must verify their phone before sending SMS.`);
            } else {
                toast.error(msg);
            }
        } finally {
            quickSendInFlight.current = false;
            setQuickSending(false);
        }
    };

    const handleBroadcastSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        if (broadcastBlocked) return;
        setConfirmingBroadcast(true);
    };

    const executeBroadcast = async () => {
        // Bulk Send may leave a webhook draft. Broadcast never targets endpoints.
        if (formData.channel === 'webhook') {
            toast.error('Use Bulk Send for webhook endpoints or choose a broadcast channel.');
            setConfirmingBroadcast(false);
            return;
        }
        if (broadcastWorkflowTriggerId && broadcastScheduleEnabled) {
            toast.error('Workflow broadcasts run immediately. Turn off scheduling or remove the workflow.');
            setConfirmingBroadcast(false);
            return;
        }
        const scheduledAt = broadcastScheduleEnabled ? broadcastScheduledAt : undefined;
        if (broadcastScheduleEnabled && !scheduledAt) {
            toast.error('Choose a send time before scheduling.');
            setConfirmingBroadcast(false);
            return;
        }
        if (scheduledAt && !Number.isFinite(new Date(scheduledAt).getTime())) {
            toast.error('Scheduled time must be a valid date and time.');
            setConfirmingBroadcast(false);
            return;
        }
        if (scheduledAt && new Date(scheduledAt) <= new Date()) {
            toast.error('Scheduled time must be in the future.');
            setConfirmingBroadcast(false);
            return;
        }

        if (checkVerificationAndBlock(formData.channel)) return;

        setConfirmingBroadcast(false);
        setIsSubmitting(true);
        advancedHistoryScope.stop?.();
        advancedHistoryScope.stop = null;
        const historyRevisionBeforeSend = getApiQueryCacheRevision(notificationsCacheKey);

        try {
            const customData = parseCustomData(dataInput);
            if (customData === null) {
                toast.error('Invalid JSON in custom data');
                setIsSubmitting(false);
                return;
            }

            const useWorkflow = !!broadcastWorkflowTriggerId;
            const isMeta = isMetaSelection(formData.template_id || '');
            if (!useWorkflow && !formData.template_id) {
                toast.error('Select a template or a workflow to trigger');
                setIsSubmitting(false);
                return;
            }
            const metaTpl = isMeta ? findMetaTemplate(formData.template_id!) : undefined;
            const broadcastDigestRule = broadcastDigestRuleId ? digestRules.find(r => r.id === broadcastDigestRuleId) : null;

            const metaPayload = isMeta && metaTpl ? buildMetaWhatsappTemplateData(
                metaTpl.name,
                metaTpl.language || 'en_US',
                extractVariablesFromMetaTemplate(metaTpl),
                formMetaVars
            ) : null;
            if (isMeta && metaTpl) {
                const vErr = metaVariablesIncompleteMessage(metaTpl, formMetaVars);
                if (vErr) {
                    toast.error(vErr);
                    setIsSubmitting(false);
                    return;
                }
            }

            let mergedData = customData as Record<string, unknown>;
            if (isMeta && metaPayload) {
                mergedData = mergeMetaData(mergedData, metaPayload);
            }

            const richPayload = !isRichContentEmpty(advRichContent) ? richContentToPayload(advRichContent) : {};
            const payload: BroadcastNotificationRequest = {
                channel: formData.channel,
                priority: formData.priority,
                template_id: (useWorkflow || isMeta) ? undefined : formData.template_id,
                data: mergedData,
                scheduled_at: scheduledAt,
                workflow_trigger_id: broadcastWorkflowTriggerId || undefined,
                topic_key: broadcastTopicKey || undefined,
                metadata: broadcastDigestRule ? { digest_key: broadcastDigestRule.digest_key } : undefined,
                ...richPayload,
            };

            let refreshFromList = true;
            const body = JSON.stringify(payload);
            if (!broadcastAttempt.current || broadcastAttempt.current.body !== body) {
                const key = typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
                    ? crypto.randomUUID() : `broadcast-${Date.now()}-${Math.random().toString(36).slice(2)}`;
                broadcastAttempt.current = { body, key };
            }
            const result = await notificationsAPI.broadcast(apiKey, payload, broadcastAttempt.current.key);
            if (!useWorkflow) {
                // Full success normally has no recipient outcomes; partial
                // outcomes may be capped. Reconcile the actual scoped page.
                reconcileHistoryList(historyRevisionBeforeSend, 'Broadcast');
                refreshFromList = false;
            }
            if (result?.partial === true || (typeof result?.unknown === 'number' && result.unknown > 0)) {
                const count = (value: unknown) => typeof value === 'number' && Number.isSafeInteger(value) && value >= 0 ? value.toLocaleString() : 'unknown';
                const message = useWorkflow
                    ? `Workflows started for ${count(result.sent)} of ${count(result.total)} recipients. ${count(result.rejected ?? 0)} rejected, ${count(result.unknown ?? 0)} unknown. Check workflow history before retrying.${result.operation_id ? ' Operation ' + result.operation_id : ''}`
                    : `Broadcast partially accepted: ${count(result.sent)} accepted, ${count(result.rejected ?? 0)} rejected, ${count(result.unknown ?? 0)} unknown, ${count(result.not_attempted ?? 0)} not attempted. Review operation ${result.operation_id ?? 'in notification history'} before another broadcast.`;
                setBroadcastOutcome(message);
                toast.warning(message);
                if (refreshFromList) refresh();
                return;
            }
            broadcastAttempt.current = null;
            if (result?.total === 0 && result.sent === 0) {
                const message = useWorkflow ? 'No recipients. No workflows started.' : 'No recipients. No notifications sent.';
                setBroadcastOutcome(message);
                toast.warning(message);
                return;
            }
            setBroadcastOutcome('');

            resetAdvRichContent();
            setBroadcastScheduledAt(undefined);
            setBroadcastScheduleEnabled(false);
            setFormData(previous => ({
                ...createEmptyForm(),
                scheduled_at: previous.scheduled_at,
                recurrence: previous.recurrence,
            }));
            setDataInput('');
            setBroadcastWorkflowTriggerId('');
            setBroadcastTopicKey('');
            setBroadcastDigestRuleId('');
            setFormMetaVars({});
            setFormMetaPreviewOpen(false);
            clearFormMedia();
            if (refreshFromList) refresh();
            toast.success(useWorkflow ? 'Workflows triggered successfully.' : 'Broadcast initiated successfully.');
        } catch (error) {
            console.error('Failed to broadcast notification:', error);
			if (broadcastAttempt.current) setBroadcastOutcome('Broadcast response unavailable. Retry this same attempt to check its receipt; review the outcome before starting another broadcast.');
            const msg = extractErrorMessage(error, 'Failed to broadcast notification');
            if (msg.includes('phone_verification_required')) {
                toast.error(`${formData.channel === 'whatsapp' ? 'WhatsApp' : 'SMS'} failed: The application owner must verify their phone before sending SMS.`);
            } else {
                toast.error(msg);
            }
        } finally {
            setIsSubmitting(false);
        }
    };

    const handleSendNotification = async (e: React.FormEvent) => {
        e.preventDefault();
        if (advSendInFlight.current) return;
        if (formData.workflow_trigger_id && workflowSendWarning) {
            toast.error(workflowSendWarning);
            return;
        }

        if (advScheduleEnabled && !formData.scheduled_at) {
            toast.error('Choose a send time before scheduling.');
            return;
        }
        if (formData.scheduled_at && !Number.isFinite(new Date(formData.scheduled_at).getTime())) {
            toast.error('Scheduled time must be a valid date and time.');
            return;
        }
        if (formData.scheduled_at && new Date(formData.scheduled_at) <= new Date()) {
            toast.error('Scheduled time must be in the future.');
            return;
        }

        const limit = formData.recurrence?.count;
        if (limit !== undefined && (!Number.isSafeInteger(limit) || limit < 1)) {
            toast.error('Max occurrences must be a whole number of at least 1.');
            return;
        }
        if (formData.recurrence?.end_date === '') {
            toast.error('Choose a valid end time or remove the end date.');
            return;
        }
        if (advRecurrenceEnabled && !formData.recurrence?.cron_expression) {
            toast.error('Choose a repeat frequency before scheduling.');
            return;
        }

        if (checkVerificationAndBlock(formData.channel)) return;

        advSendInFlight.current = true;
        setAdvSending(true);
        advancedHistoryScope.stop?.();
        advancedHistoryScope.stop = null;
        const historyRevisionBeforeSend = getApiQueryCacheRevision(notificationsCacheKey);
        try {
            const customData = parseCustomData(dataInput);
            if (customData === null) {
                toast.error('Invalid JSON in custom data');
                return;
            }

            const userIds = selectedUsers.length > 0 ? selectedUsers : (formData.user_id ? [formData.user_id] : []);
            const requiresUser = !WEBHOOK_LIKE_CHANNELS.includes(formData.channel);
            if (requiresUser && userIds.length === 0) {
                toast.error('Select at least one user.');
                return;
            }
            if (formData.channel === 'webhook' && selectedTargets.length === 0 && !formSelectedTemplate?.webhook_target) {
                toast.error('Select at least one webhook endpoint.');
                return;
            }

            const advDigestRule = advDigestRuleId ? digestRules.find(r => r.id === advDigestRuleId) : null;
            const isMeta = isMetaSelection(formData.template_id || '');
            const metaTpl = isMeta ? findMetaTemplate(formData.template_id!) : undefined;

            const metaPayload = isMeta && metaTpl ? buildMetaWhatsappTemplateData(
                metaTpl.name,
                metaTpl.language || 'en_US',
                extractVariablesFromMetaTemplate(metaTpl),
                formMetaVars
            ) : null;
            if (isMeta && metaTpl) {
                const vErr = metaVariablesIncompleteMessage(metaTpl, formMetaVars);
                if (vErr) {
                    toast.error(vErr);
                    return;
                }
            }

            let finalData = customData as Record<string, unknown>;
            if (isMeta && metaPayload) {
                finalData = mergeMetaData(finalData, metaPayload);
            }

            const richPayload = !isRichContentEmpty(advRichContent) ? richContentToPayload(advRichContent) : {};
            const payload: NotificationRequest = {
                user_id: '',
                channel: formData.channel,
                priority: formData.priority,
                template_id: (isMeta) ? undefined : (formData.template_id || undefined),
                data: finalData,
                scheduled_at: formData.scheduled_at,
                recurrence: formData.recurrence,
                workflow_trigger_id: formData.workflow_trigger_id || undefined,
                metadata: advDigestRule ? { digest_key: advDigestRule.digest_key } : undefined,
                media_url: (formData as any).media_url || undefined,
                // Rich webhook content as top-level fields (backend DTO contract).
                ...richPayload,
            };

            if (formData.channel === 'webhook') {
                const pinned = formSelectedTemplate?.webhook_target || '';
                const targets = selectedTargets.length > 0 ? selectedTargets : (pinned ? [pinned] : []);
                const sendPromises = targets.map((target) =>
                    notificationsAPI.send(apiKey, { ...payload, webhook_target: target })
                );
                // Keep the submit guard until every launched endpoint finishes,
                // even when an earlier endpoint has already failed.
                const outcomes = await Promise.allSettled(sendPromises);
                reconcileAdvancedHistory(outcomes.flatMap(outcome => outcome.status === 'fulfilled' && outcome.value ? [outcome.value] : []), historyRevisionBeforeSend);
                const failed = outcomes.find(outcome => outcome.status === 'rejected');
                if (failed?.status === 'rejected') throw failed.reason;
            } else if (userIds.length > 1) {
                const result = await notificationsAPI.sendBulk(apiKey, {
                    user_ids: userIds,
                    channel: payload.channel,
                    priority: payload.priority,
                    template_id: payload.template_id,
                    scheduled_at: payload.scheduled_at,
                    recurrence: payload.recurrence,
                    data: payload.data,
                    metadata: payload.metadata,
                    media_url: payload.media_url,
                    // Rich webhook content propagates to bulk recipients identically.
                    ...richPayload,
                });
                reconcileAdvancedHistory(Array.isArray(result?.items) ? result.items : [], historyRevisionBeforeSend);
                if (Number.isSafeInteger(result?.sent) && Number.isSafeInteger(result?.total)
                    && result.sent >= 0 && result.total > result.sent) {
                    toast.warning(`${result.sent} of ${result.total} accepted. Review recipients and delivery history before sending again.`);
                    return;
                }
            } else {
                const singleUserId = userIds[0] || formData.user_id;
                const accepted = await notificationsAPI.send(apiKey, { ...payload, user_id: singleUserId });
                reconcileAdvancedHistory(accepted ? [accepted] : [], historyRevisionBeforeSend);
            }

            resetAdvRichContent();
            setShowSendForm(false);
            setFormData(createEmptyForm());
            setSelectedUsers([]);
            setSelectedTargets([]);
            setDataInput('');
            setAdvDigestRuleId('');
            clearFormMedia();
            toast.success('Notifications accepted. Check delivery status in history.');
        } catch (error) {
            console.error('Failed to send notification:', error);
            const msg = extractErrorMessage(error, 'Failed to send notification');
            if (msg.includes('phone_verification_required')) {
                toast.error(`${formData.channel === 'whatsapp' ? 'WhatsApp' : 'SMS'} failed: The application owner must verify their phone before sending SMS.`);
            } else {
                toast.error(msg);
            }
        } finally {
            advSendInFlight.current = false;
            setAdvSending(false);
        }
    };

    const getStatusBadgeClass = (status: string) => {
        switch (status?.toLowerCase()) {
            case 'sent': return 'bg-green-100 text-green-800 border-green-300';
            case 'failed': return 'bg-red-100 text-red-800 border-red-300';
            case 'pending': return 'bg-yellow-100 text-yellow-800 border-yellow-300';
            case 'queued': return 'bg-blue-100 text-blue-800 border-blue-300';
            case 'digested': return 'bg-cyan-100 text-cyan-800 border-cyan-300';
            case 'delivered': return 'bg-teal-100 text-teal-800 border-teal-300';
            case 'snoozed': return 'bg-purple-100 text-purple-800 border-purple-300';
            case 'archived': return 'bg-gray-100 text-gray-800 border-gray-300';
            case 'read': return 'bg-sky-100 text-sky-800 border-sky-300';
            case 'dead_letter': return 'bg-red-200 text-red-800 border-red-400';
            default: return 'bg-gray-100 text-gray-700 border-gray-300';
        }
    };

    return (
        <Card>
            <CardHeader>
                <div className="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-3">
                    <CardTitle>Notifications</CardTitle>
                    {canWrite && <div className="grid grid-cols-1 min-[390px]:grid-cols-2 gap-2 max-sm:[&>button:last-child]:col-span-full sm:flex sm:flex-wrap sm:items-center sm:justify-end">
                        <Button variant="outline" size="sm" className="min-h-11" onClick={handleMarkPageRead} disabled={bulkActing || !notifications.some(item => item.user_id && (item.status === 'sent' || item.status === 'delivered'))} title="Mark unread sent or delivered notifications on this page as read">
                            <CheckSquare className="h-3.5 w-3.5 sm:mr-1.5" />Mark page read
                        </Button>
                        <Button variant="outline" size="sm" className="min-h-11" onClick={() => setShowBatchSend(true)} title="Upload CSV to send batch notifications">
                            <Send className="h-3.5 w-3.5 sm:mr-1.5" />Batch CSV Upload
                        </Button>
                        <Button
                            size="sm"
                            className="min-h-11"
                            variant={showSendForm ? "outline" : "default"}
                            onClick={() => setShowSendForm(!showSendForm)}
                        >
                            {showSendForm ? 'Hide Send Form' : 'Create Notification'}
                        </Button>
                    </div>}
                </div>
            </CardHeader>
            <CardContent>
                {canWrite && showSendForm && (
                    <Tabs defaultValue="quick" onValueChange={() => setConfirmingBroadcast(false)} className="mb-8 min-w-0 [&_[data-slot=tabs-content]]:min-w-0">
                        <TabsList className="grid min-h-[50px] w-full grid-cols-3 sm:w-fit">
                            <TabsTrigger className="min-h-11 min-w-0 max-sm:whitespace-normal max-sm:px-1 max-sm:text-xs" value="quick">Quick Send</TabsTrigger>
                            <TabsTrigger className="min-h-11 min-w-0 max-sm:whitespace-normal max-sm:px-1 max-sm:text-xs" value="advanced">Bulk Send</TabsTrigger>
                            <TabsTrigger className="min-h-11 min-w-0 max-sm:whitespace-normal max-sm:px-1 max-sm:text-xs" value="broadcast">Broadcast</TabsTrigger>
                        </TabsList>

                        {/* ── Quick Send Tab ── */}
                        <TabsContent value="quick">
                            <div className={SEND_FORM_SHELL_CLASS}>
                                <p className={SEND_FORM_INFO_CLASS}>Send a notification using email or user ID and a template name. No UUIDs required.</p>
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    <div className="space-y-2">
                                        <Label htmlFor="quickTo">
                                            To (Recipient)
                                            {isQuickWebhookLike && <span className="font-normal text-muted-foreground text-xs"> (N/A for webhook channels)</span>}
                                        </Label>
                                        {quickToManual ? (
                                            <>
                                                <Input
                                                    id="quickTo"
                                                    value={isQuickWebhookLike ? '' : quickTo}
                                                    onChange={e => setQuickTo(e.target.value)}
                                                    placeholder={isQuickWebhookLike ? 'Not required for webhook channels' : 'john@example.com or external_id'}
                                                    disabled={isQuickWebhookLike}
                                                />
                                                <button
                                                    type="button"
                                                    className="min-h-11 text-left text-xs text-primary hover:underline"
                                                    onClick={() => setQuickToManual(false)}
                                                >
                                                    ← Back to user list
                                                </button>
                                            </>
                                        ) : (
                                            <>
                                                <UserSearchSelect
                                                    id="quickTo"
                                                    apiKey={apiKey}
                                                    value={isQuickWebhookLike ? '' : quickTo}
                                                    onChange={setQuickTo}
                                                    disabled={isQuickWebhookLike}
                                                    placeholder={isQuickWebhookLike ? 'Not required for webhook channels' : 'Select a user'}
                                                />
                                                <button
                                                    type="button"
                                                    className="min-h-11 text-left text-xs text-muted-foreground hover:text-primary hover:underline"
                                                    onClick={() => { setQuickToManual(true); setQuickTo(''); }}
                                                >
                                                    Enter email or ID manually
                                                </button>
                                            </>
                                        )}
                                    </div>
                                    <div className="space-y-2">
                                        <Label htmlFor="quickTemplate">Template</Label>
                                        <Select value={quickTemplateId} onValueChange={(value) => {

                                            if (value !== quickTemplateId) setQuickWebhookTarget('');
                                            setQuickTemplateId(value);
                                            setQuickMetaPreviewOpen(false);
                                            if (isMetaSelection(value)) {
                                                const tpl = findMetaTemplate(value);
                                                const keys = extractVariablesFromMetaTemplate(tpl);
                                                const seed: Record<string, string> = {};
                                                for (const k of keys) seed[k] = '';
                                                setQuickData(seed);
                                            } else {
                                                // Pre-fill variables with sample_data
                                                const selected = templates.find(t => t.id === value);
                                                if (selected?.channel !== 'whatsapp' && quickMedia?.previewUrl) {
                                                    URL.revokeObjectURL(quickMedia.previewUrl);
                                                    setQuickMedia(null);
                                                }
                                                const sample = getSampleData(selected);
                                                if (Object.keys(sample).length > 0) {
                                                    setQuickData(
                                                        selected?.channel === 'whatsapp' && quickMedia
                                                            ? { ...sample, media_url: quickMedia.url }
                                                            : sample,
                                                    );
                                                } else {
                                                    setQuickData(
                                                        selected?.channel === 'whatsapp' && quickMedia
                                                            ? { media_url: quickMedia.url }
                                                            : {},
                                                    );
                                                }
                                            }
                                        }}>
                                            <SelectTrigger id="quickTemplate" className={NOTIFICATION_SELECT_CLASS}>
                                                <SelectValue placeholder="Select a template" />
                                            </SelectTrigger>
                                            <NotificationOptions>
                                                {(templates || []).map(t => (
                                                    <SelectItem key={t.id} value={t.id} disabled={t.channel === 'whatsapp'}>
                                                        {t.name} ({t.channel}{t.channel === 'whatsapp' ? ' (Upcoming)' : ''}){appId && t.app_id !== appId ? ' · Linked' : ''}
                                                    </SelectItem>
                                                ))}

                                                {metaApproved.length > 0 && (
                                                    <>
                                                        <div className="px-2 py-1.5 text-xs font-semibold text-muted-foreground border-t mt-1 pt-1">Meta WhatsApp Templates</div>
                                                        {metaApproved.map(t => (
                                                            <SelectItem key={t.name} value={`meta:${t.name}`}>
                                                                {t.name} (whatsapp)
                                                            </SelectItem>
                                                        ))}
                                                    </>
                                                )}
                                                <div className="px-2 py-1.5 text-xs font-semibold text-muted-foreground border-t mt-1 pt-1">WhatsApp Direct</div>
                                                <SelectItem value="freeform:whatsapp" disabled>
                                                    WhatsApp (Upcoming)
                                                </SelectItem>
                                            </NotificationOptions>
                                        </Select>
                                    </div>
                                </div>
                                {quickVariables.length > 0 && (
                                    <div className={`${SEND_FORM_SECTION_CLASS} p-4 space-y-3`}>
                                        <div className="flex items-center justify-between">
                                            <span className="text-sm font-medium flex flex-wrap items-center gap-2">
                                                Template Variables
                                                <Badge variant="secondary" className="text-xs">{quickVariables.length}</Badge>
                                                {quickSelectedTemplate?.metadata?.sample_data && (
                                                    <span className="text-xs text-muted-foreground font-normal">• sample data pre-filled</span>
                                                )}
                                            </span>
                                        </div>
                                        <p className="text-xs text-muted-foreground">
                                            Fill variables directly here, or use <strong>Preview</strong> to edit in the preview panel.
                                        </p>
                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                            {quickVariables.map((v, index) => {
                                                const fieldId = `${quickVariableId}-${index}`;
                                                const sampleVal = quickSelectedTemplate?.metadata?.sample_data?.[v];
                                                const isDateVar = v.toLowerCase() === 'date';
                                                const currentVal = quickData[v] || '';
                                                return (
                                                    <div key={v} className="min-w-0 space-y-1">
                                                        <Label htmlFor={fieldId} className="text-xs text-muted-foreground [overflow-wrap:anywhere]">{v}</Label>
                                                        {isDateVar ? (
                                                            <Input id={fieldId}
                                                                type="date"
                                                                value={toISODateOnly(currentVal)}
                                                                onChange={(e) => setQuickData((d) => ({ ...d, [v]: formatDateForTemplate(e.target.value) }))}
                                                                className={currentVal ? 'min-h-11' : 'min-h-11 text-muted-foreground'}
                                                            />
                                                        ) : (
                                                            <Input id={fieldId}
                                                                value={currentVal}
                                                                onChange={(e) => setQuickData((d) => ({ ...d, [v]: e.target.value }))}
                                                                placeholder={sampleVal ? String(sampleVal) : v}
                                                                className={currentVal ? 'min-h-11' : 'min-h-11 text-muted-foreground'}
                                                            />
                                                        )}
                                                    </div>
                                                );
                                            })}
                                        </div>
                                    </div>
                                )}

                                {/* Meta WhatsApp Template variables + inline WhatsApp preview */}
                                {quickSelectedMetaTemplate && (
                                    <div className={`${SEND_FORM_SECTION_CLASS} p-4 space-y-3`}>
                                        <div className="flex items-center justify-between">
                                            <span className="text-sm font-medium flex flex-wrap items-center gap-2">
                                                Template Variables
                                                {quickMetaVariableKeys.length > 0 && (
                                                    <Badge variant="secondary" className="text-xs">{quickMetaVariableKeys.length}</Badge>
                                                )}
                                                <span className="text-xs text-muted-foreground font-normal">• Meta WhatsApp template</span>
                                            </span>
                                        </div>
                                        {quickMetaVariableKeys.length === 0 ? (
                                            <p className="text-xs text-muted-foreground">This template has no variables.</p>
                                        ) : (
                                            <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                                {quickMetaVariableKeys.map((k) => {
                                                    const currentVal = quickData[k] || '';
                                                    return (
                                                        <div key={k} className="space-y-1">
                                                            <Label className="text-xs text-muted-foreground">
                                                                <code className="bg-muted px-1 rounded mr-1">{`{{${k}}}`}</code>
                                                            </Label>
                                                            <Input
                                                                value={currentVal}
                                                                onChange={(e) => setQuickData((d) => ({ ...d, [k]: e.target.value }))}
                                                                placeholder={`Value for {{${k}}}`}
                                                                className={currentVal ? '' : 'text-muted-foreground'}
                                                            />
                                                        </div>
                                                    );
                                                })}
                                            </div>
                                        )}
                                        {quickMetaPreviewOpen && (
                                            <div className="pt-2 flex justify-center">
                                                <WhatsAppPreview
                                                    body={getMetaTemplateBody(quickSelectedMetaTemplate)}
                                                    variables={quickData}
                                                    header={quickSelectedMetaTemplate.name}
                                                />
                                            </div>
                                        )}
                                    </div>
                                )}
                                {/* Free-form WhatsApp message (24h customer service window) */}
                                {isFreeformWhatsApp && (
                                    <div className={`${SEND_FORM_SECTION_CLASS} p-4 space-y-3`}>
                                        <div className="flex items-center justify-between">
                                            <span className="text-sm font-medium flex items-center gap-2">
                                                Free-form WhatsApp Message
                                                <Badge variant="secondary" className="text-xs">24h window</Badge>
                                            </span>
                                        </div>
                                        <p className="text-xs text-muted-foreground">
                                            Send a direct message without a pre-approved template. Only works within 24 hours of the user&apos;s last incoming message.
                                        </p>
                                        <div className="space-y-1">
                                            <Label className="text-xs">Title (optional, shown bold)</Label>
                                            <Input
                                                value={quickFreeformTitle}
                                                onChange={(e) => setQuickFreeformTitle(e.target.value)}
                                                placeholder="e.g. Order Update"
                                                className="h-8 text-sm"
                                            />
                                        </div>
                                        <div className="space-y-1">
                                            <Label className="text-xs">Message Body</Label>
                                            <textarea
                                                className="flex min-h-[80px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                                                value={quickFreeformBody}
                                                onChange={(e) => setQuickFreeformBody(e.target.value)}
                                                placeholder="Type your WhatsApp message here..."
                                            />
                                        </div>
                                    </div>
                                )}

                                {(isFreeformWhatsApp || quickSelectedTemplate?.channel === 'whatsapp') && (
                                    <div className="space-y-2 border-t border-border/50 pt-4 mt-2">
                                        <Label className="text-xs font-semibold text-muted-foreground uppercase tracking-wider">Image Attachment (optional)</Label>
                                        {!quickMedia && (
                                            <label
                                                htmlFor="quickMediaUploadFreeform"
                                                className="flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-border bg-muted/30 p-5 cursor-pointer hover:bg-muted/50 transition-colors"
                                            >
                                                <UploadCloud className="h-7 w-7 text-muted-foreground" />
                                                <span className="text-sm font-medium">Click to upload image</span>
                                                <span className="text-xs text-muted-foreground">JPEG, PNG, GIF, WebP — max 16 MB</span>
                                                <input
                                                    id="quickMediaUploadFreeform"
                                                    type="file"
                                                    accept="image/jpeg,image/png,image/gif,image/webp"
                                                    className="hidden"
                                                    onChange={async (e) => {
                                                        const file = e.target.files?.[0];
                                                        if (!file) return;
                                                        if (file.size > 16 * 1024 * 1024) {
                                                            toast.error(`${file.name} is too large (max 16 MB)`);
                                                            return;
                                                        }
                                                        const localUrl = URL.createObjectURL(file);
                                                        try {
                                                            toast.info(`Uploading ${file.name}...`);
                                                            const result = await mediaAPI.upload(apiKey, file);
                                                            setQuickMedia(prev => {
                                                                if (prev?.previewUrl) URL.revokeObjectURL(prev.previewUrl);
                                                                return { url: result.url, previewUrl: localUrl, type: file.type, name: file.name };
                                                            });
                                                            setQuickData(d => ({ ...d, media_url: result.url }));
                                                            toast.success('Image uploaded');
                                                        } catch (err) {
                                                            URL.revokeObjectURL(localUrl);
                                                            toast.error(`Upload failed for ${file.name}: ` + extractErrorMessage(err));
                                                        }
                                                    }}
                                                />
                                            </label>
                                        )}
                                        {quickMedia && (
                                            <div className="flex items-center justify-between p-3 rounded-lg border border-border bg-muted/30">
                                                <div className="flex items-center gap-3 min-w-0">
                                                    <img src={quickMedia.previewUrl} alt={quickMedia.name} className="h-12 w-12 rounded object-cover border border-border" />
                                                    <div className="min-w-0">
                                                        <p className="text-sm font-medium truncate">{quickMedia.name}</p>
                                                        <p className="text-xs text-muted-foreground truncate">{quickMedia.url}</p>
                                                    </div>
                                                </div>
                                                <Button
                                                    className="bg-red-400/10 hover:bg-red-400/20 text-red-500 border-red-200"
                                                    variant="outline"
                                                    size="sm"
                                                    onClick={() => {
                                                        URL.revokeObjectURL(quickMedia.previewUrl);
                                                        setQuickMedia(null);
                                                        setQuickData(d => { const next = { ...d }; delete next.media_url; return next; });
                                                    }}
                                                >
                                                    <X className="h-3.5 w-3.5" />
                                                </Button>
                                            </div>
                                        )}
                                    </div>
                                )}
                                {quickSelectedTemplate?.channel === 'webhook' && quickWebhookTarget && !listedQuickTarget && (
                                    <p role="status" className="text-sm text-muted-foreground">
                                        {unavailableOverride
                                            ? 'The selected provider is no longer listed. Choose another provider before sending.'
                                            : 'This template uses a destination outside the current provider list. Check the template before sending.'}
                                    </p>
                                )}
                                {quickSelectedTemplate?.channel === 'webhook' && (
                                    webhooks && Object.keys(webhooks).length > 0 ? (
                                        <div className="space-y-2 border-t border-border/50 pt-4 mt-2">
                                            <Label htmlFor="quickWebhookTarget">Saved webhook provider</Label>
                                            <Select value={listedQuickTarget} onValueChange={setQuickWebhookTarget}>
                                                <SelectTrigger id="quickWebhookTarget" className={NOTIFICATION_SELECT_CLASS}>
                                                    <SelectValue placeholder={quickWebhookTarget && !unavailableOverride ? "Use template destination" : "Select webhook endpoint"} />
                                                </SelectTrigger>
                                                <NotificationOptions>
                                                    {Object.keys(webhooks).map((name) => (
                                                        <SelectItem key={name} value={name}>{name}</SelectItem>
                                                    ))}
                                                </NotificationOptions>
                                            </Select>
                                            <WebhookProviderGuidance appId={appId} loading={providersLoading} error={providersError} />
                                        </div>
                                    ) : (
                                        <div className="rounded-md border border-dashed border-border bg-muted/30 p-4 text-center mt-2">
                                            <WebhookProviderGuidance appId={appId} empty loading={providersLoading} error={providersError} />
                                        </div>
                                    )
                                )}
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    <div className="space-y-2">
                                        <Label htmlFor="quickPriority">Priority</Label>
                                        <Select value={quickPriority} onValueChange={setQuickPriority}>
                                            <SelectTrigger id="quickPriority" className={NOTIFICATION_SELECT_CLASS}>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <NotificationOptions>
                                                <SelectItem value="low">Low</SelectItem>
                                                <SelectItem value="normal">Normal</SelectItem>
                                                <SelectItem value="high">High</SelectItem>
                                                <SelectItem value="critical">Critical</SelectItem>
                                            </NotificationOptions>
                                        </Select>
                                    </div>
                                </div>

                                {/* Digest rule (batch notifications) */}
                                {digestRules.length > 0 && quickSelectedTemplate && !quickSelectedTemplateIsLinked && (
                                    <div className="space-y-2">
                                        <Label htmlFor="quickDigestRule" className="flex items-center gap-1.5">
                                            <Layers className="h-3.5 w-3.5" />
                                            Use digest rule
                                        </Label>
                                        <Select value={quickDigestRuleId || '__none__'} onValueChange={v => setQuickDigestRuleId(v === '__none__' ? '' : v)}>
                                            <SelectTrigger id="quickDigestRule" className={NOTIFICATION_SELECT_CLASS}>
                                                <SelectValue placeholder="Send immediately (no batching)" />
                                            </SelectTrigger>
                                            <NotificationOptions>
                                                <SelectItem value="__none__">Send immediately (no batching)</SelectItem>
                                                {(digestRules || [])
                                                    .filter(r => r.status === 'active' && r.channel === (quickSelectedTemplate?.channel || 'email'))
                                                    .map(r => (
                                                        <SelectItem key={r.id} value={r.id}>
                                                            {r.name} ({r.digest_key}, {r.window})
                                                        </SelectItem>
                                                    ))}
                                            </NotificationOptions>
                                        </Select>
                                        <p className="text-xs text-muted-foreground">Batch this notification with others for the same user. One digest rule at a time.</p>
                                    </div>
                                )}

                                {/* Schedule toggle */}
                                <div className={SEND_FORM_SECTION_CLASS}>
                                    <button
                                        type="button"
                                        className="flex w-full items-center justify-between px-4 py-3 text-sm font-medium hover:bg-muted/50 transition-colors"
                                        onClick={() => {
                                            const next = !quickScheduleEnabled;
                                            setQuickScheduleEnabled(next);
                                            if (!next) setQuickScheduledAt('');
                                        }}
                                    >
                                        <span className="flex items-center gap-2">
                                            <Clock className="h-4 w-4" />
                                            Schedule for later
                                        </span>
                                        <div className={`w-9 h-5 rounded-full transition-colors ${quickScheduleEnabled ? 'bg-primary' : 'bg-muted-foreground/30'} relative`}>
                                            <div className={`absolute top-0.5 h-4 w-4 rounded-full bg-white transition-transform ${quickScheduleEnabled ? 'translate-x-4' : 'translate-x-0.5'}`} />
                                        </div>
                                    </button>
                                    {quickScheduleEnabled && (
                                        <div className="px-2 sm:px-4 pb-4 pt-1 space-y-2">
                                            <Label htmlFor="quickScheduledAt">Send at</Label>
                                            <Input
                                                id="quickScheduledAt"
                                                type="datetime-local"
                                                className="min-h-11 min-w-0 w-full max-sm:px-1 max-sm:text-xs"
                                                required
                                                min={nowInTimezone(scheduleTimezone)}
                                                value={quickScheduledAt}
                                                onChange={e => setQuickScheduledAt(e.target.value)}
                                            />
                                            <div className="space-y-1">
                                                <Label htmlFor="quickScheduleTz" className="text-xs">Timezone</Label>
                                                <TimezonePicker
                                                    id="quickScheduleTz"
                                                    value={scheduleTimezone}
                                                    onChange={setScheduleTimezone}
                                                    placeholder="Search timezone..."
                                                />
                                            </div>
                                        </div>
                                    )}
                                </div>

                                {(() => {
                                    const quickEffectiveChannel: string | undefined =
                                        (isFreeformWhatsApp)
                                            ? 'whatsapp'
                                            : quickSelectedTemplate?.channel;
                                    if (!quickEffectiveChannel || !ATTACHMENT_CAPABLE_CHANNELS.includes(quickEffectiveChannel)) {
                                        return null;
                                    }
                                    return (
                                        <div className="space-y-3 border-t border-border/50 pt-4 mt-2">
                                            <RichContentEditor value={quickRichContent} onChange={handleQuickRichContentChange} apiKey={apiKey} />
                                            {!isRichContentEmpty(quickRichContent) && quickSelectedTemplate && (
                                                <ChannelPreview
                                                    channel={quickSelectedTemplate.channel}
                                                    content={{
                                                        title: quickSelectedTemplate.name,
                                                        body: quickSelectedTemplate.body?.slice(0, 200),
                                                        ...richContentToPayload(quickRichContent),
                                                    }}
                                                />
                                            )}
                                        </div>
                                    );
                                })()}

                                <div className="flex flex-wrap justify-end gap-2 [&>button]:min-h-11 max-sm:[&>button]:w-full">
                                    {quickTemplateId && (
                                        <Button
                                            variant="outline"
                                            disabled={
                                                !quickSelectedMetaTemplate &&
                                                (!!activePreviews[quickTemplateId]?.loading || !quickTemplateId)
                                            }
                                            onClick={() => {
                                                if (quickSelectedMetaTemplate) {
                                                    setQuickMetaPreviewOpen((v) => !v);
                                                } else {
                                                    renderQuickPreview();
                                                }
                                            }}
                                        >
                                            <Eye className="w-4 h-4 mr-1" />
                                            {quickSelectedMetaTemplate
                                                    ? (quickMetaPreviewOpen ? 'Hide Preview' : 'Preview')
                                                    : (activePreviews[quickTemplateId]?.loading ? 'Rendering...' : 'Preview')}
                                        </Button>
                                    )}
                                    <Button className="min-h-11" aria-busy={quickSending} onClick={() => handleQuickSend()} disabled={quickSending || (!isQuickWebhookLike && !quickTo) || !quickTemplateId
                                        || (quickSelectedTemplate?.channel === 'webhook' && (!quickWebhookTarget || unavailableOverride))}>
                                        {quickSending ? 'Sending...' : quickScheduleEnabled ? 'Schedule Notification' : 'Send Notification'}
                                    </Button>
                                    <Dialog open={quickBlankReview.length > 0} onOpenChange={open => {
                                        if (!open) setQuickBlankReview([]);
                                    }}>
                                        <DialogContent className="max-w-md">
                                            <DialogHeader>
                                                <DialogTitle>Review empty template fields</DialogTitle>
                                                <DialogDescription className="max-h-48 overflow-y-auto [overflow-wrap:anywhere]">
                                                    No value was entered for {quickBlankReview.join(', ')}. Check the preview or continue if these fields are optional.
                                                </DialogDescription>
                                            </DialogHeader>
                                            <DialogFooter>
                                                <Button className="min-h-11" variant="outline" onClick={() => setQuickBlankReview([])}>
                                                    Back to editing
                                                </Button>
                                                <Button className="min-h-11" disabled={quickSending} onClick={() => {
                                                    setQuickBlankReview([]);
                                                    void handleQuickSend(true);
                                                }}>
                                                    {quickScheduleEnabled ? 'Schedule anyway' : 'Send anyway'}
                                                </Button>
                                            </DialogFooter>
                                        </DialogContent>
                                    </Dialog>
                                </div>
                                <CostEstimate
                                    rates={ratesError ? null : billingRates} usage={billingUsage} billingEnabled={billingEnabled} loading={ratesLoading || billingLoading}
                                    channel={quickSelectedTemplate?.channel || (quickSelectedMetaTemplate || isFreeformWhatsApp ? 'whatsapp' : undefined)}
                                    recipientCount={isQuickWebhookLike ? 1 : quickTo.trim() ? 1 : 0}
                                />
                            </div>
                        </TabsContent>

                        {/* ── Bulk Send Tab ── */}
                        <TabsContent value="advanced">
                            <form onSubmit={handleSendNotification} className={SEND_FORM_SHELL_CLASS}>
                                <p className={`${SEND_FORM_INFO_CLASS} mb-2`}>{formData.channel === 'webhook' ? 'Send the same notification to one or more saved webhook providers.' : <>Send the <strong>same notification</strong> to multiple users at once. Select 2+ recipients to trigger a bulk send.</>}</p>
                                <CostEstimate
                                    rates={ratesError ? null : billingRates} usage={billingUsage} billingEnabled={billingEnabled} loading={ratesLoading || billingLoading}
                                    channel={formData.channel}
                                    recipientCount={WEBHOOK_LIKE_CHANNELS.includes(formData.channel)
                                        ? selectedTargets.length || (formSelectedTemplate?.webhook_target ? 1 : 0)
                                        : selectedUsers.length || (formData.user_id ? 1 : 0)}
                                />
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    <div className="space-y-2">
                                        <Label htmlFor="recipient">
                                            Recipients (Users)
                                            {WEBHOOK_LIKE_CHANNELS.includes(formData.channel) && <span className="font-normal text-muted-foreground text-xs"> (N/A for webhook channels)</span>}
                                        </Label>
                                        <UserMultiSelect
                                            apiKey={apiKey}
                                            value={WEBHOOK_LIKE_CHANNELS.includes(formData.channel) ? [] : selectedUsers}
                                            onChange={setSelectedUsers}
                                            disabled={WEBHOOK_LIKE_CHANNELS.includes(formData.channel)}
                                        />
                                        <p className="text-xs text-muted-foreground">{WEBHOOK_LIKE_CHANNELS.includes(formData.channel) ? 'Select saved providers below. No subscriber is required.' : 'Select notification recipients. These are users created in the Subscribers tab.'}</p>
                                    </div>
                                    <div className="space-y-2">
                                        <Label htmlFor="advancedChannel">Channel</Label>
                                        <Select
                                            value={formData.channel}
                                            onValueChange={(value) => {
                                                const next = value as any;
                                                // Clear template if it doesn't match the new channel
                                                const currentTemplate = templates.find(t => t.id === formData.template_id);
                                                const shouldClearTemplate = currentTemplate && currentTemplate.channel !== next;
                                                setFormData({
                                                    ...formData,
                                                    channel: next,
                                                    template_id: shouldClearTemplate ? '' : formData.template_id,
                                                });
                                                if (shouldClearTemplate) setDataInput('');
                                                if (next !== 'webhook') {
                                                    setSelectedTargets([]);
                                                }
                                                if (next !== 'whatsapp') {
                                                    clearFormMedia();
                                                }
                                            }}
                                        >
                                            <SelectTrigger id="advancedChannel" className={NOTIFICATION_SELECT_CLASS}>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <NotificationOptions>
                                                <DeliveryChannelOptions legacyChannels={templates.map(template => template.channel)} />
                                            </NotificationOptions>
                                        </Select>
                                    </div>
                                    <div className="space-y-2">
                                        <Label htmlFor="advancedTemplate">Template</Label>
                                        <Select
                                            value={formData.template_id || ''}
                                            onValueChange={(value) => {
                                                if (isMetaSelection(value)) {
                                                    const tpl = findMetaTemplate(value);
                                                    setFormData({ ...formData, template_id: value });
                                                    // Seed Meta var inputs; clear JSON data block
                                                    const seed: Record<string, string> = {};
                                                    const keys = extractVariablesFromMetaTemplate(tpl);
                                                    for (const k of keys) seed[k] = '';
                                                    setFormMetaVars(seed);
                                                    setFormMetaPreviewOpen(false);
                                                    setDataInput('');
                                                } else {
                                                    setFormData({ ...formData, template_id: value });
                                                    setFormMetaVars({});
                                                    setFormMetaPreviewOpen(false);
                                                    const selected = templates.find(t => t.id === value);
                                                    const sample = getSampleData(selected);
                                                    if (Object.keys(sample).length > 0) {
                                                        setDataInput(JSON.stringify(sample, null, 2));
                                                    } else {
                                                        setDataInput('');
                                                    }
                                                }
                                            }}
                                        >
                                            <SelectTrigger id="advancedTemplate" className={NOTIFICATION_SELECT_CLASS}>
                                                <SelectValue placeholder="Select a template" />
                                            </SelectTrigger>
                                            <NotificationOptions>
                                                {filteredTemplates.map(t => (
                                                    <SelectItem key={t.id} value={t.id}>{t.name}</SelectItem>
                                                ))}

                                                {formData.channel === 'whatsapp' && metaApproved.length > 0 && (
                                                    <>
                                                        {(filteredTemplates.length > 0) && <div className="px-2 py-1.5 text-xs font-semibold text-muted-foreground border-t mt-1 pt-1">Meta WhatsApp Templates</div>}
                                                        {(filteredTemplates.length === 0 && true) && <div className="px-2 py-1.5 text-xs font-semibold text-muted-foreground">Meta WhatsApp Templates</div>}
                                                        {metaApproved.map(t => (
                                                            <SelectItem key={t.name} value={`meta:${t.name}`}>
                                                                {t.name} (Meta)
                                                            </SelectItem>
                                                        ))}
                                                    </>
                                                )}
                                                {filteredTemplates.length === 0 && (formData.channel !== 'whatsapp' || (metaApproved.length === 0)) && (
                                                    <div className="px-2 py-3 text-sm text-muted-foreground text-center">No templates for {formData.channel}</div>
                                                )}
                                            </NotificationOptions>
                                        </Select>
                                        {filteredTemplates.length === 0 && (formData.channel !== 'whatsapp' || (metaApproved.length === 0)) && (
                                            <p className="text-xs text-amber-600">No templates found for the &quot;{formData.channel}&quot; channel. Create one in the Templates tab.</p>
                                        )}
                                    </div>

                                    {formVariables.length > 0 && (
                                        <div className="space-y-2 md:col-span-2">
                                            <div className={`${SEND_FORM_SECTION_CLASS} p-4 space-y-3`}>
                                                <div className="flex items-center gap-2">
                                                    <span className="text-sm font-medium">Template Variables</span>
                                                    <Badge variant="secondary" className="text-xs">{formVariables.length}</Badge>
                                                </div>
                                                {formVariables.length <= 2 ? (
                                                    <>
                                                        <p className="text-xs text-muted-foreground">Fill variables directly here, or use <strong>Preview</strong> to edit in the preview panel.</p>
                                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                                            {formVariables.map((v) => {
                                                                const currentVal = parsedFormData[v] || '';
                                                                const isDateVar = v.toLowerCase() === 'date';
                                                                return (
                                                                    <div key={v} className="space-y-1">
                                                                        <Label className="text-xs text-muted-foreground">{v}</Label>
                                                                        {isDateVar ? (
                                                                            <Input
                                                                                type="date"
                                                                                value={toISODateOnly(currentVal)}
                                                                                onChange={(e) => updateFormDataVariable(v, formatDateForTemplate(e.target.value))}
                                                                            />
                                                                        ) : (
                                                                            <Input
                                                                                value={currentVal}
                                                                                onChange={(e) => updateFormDataVariable(v, e.target.value)}
                                                                                placeholder={v}
                                                                            />
                                                                        )}
                                                                    </div>
                                                                );
                                                            })}
                                                        </div>
                                                    </>
                                                ) : (
                                                    <p className="text-xs text-muted-foreground">This template has more than 2 variables. Fill values through the <strong>Preview</strong> panel.</p>
                                                )}
                                            </div>
                                        </div>
                                    )}

                                    {/* Meta WhatsApp Template variables + inline WhatsApp preview */}
                                    {formSelectedMetaTemplate && (
                                        <div className="space-y-2 md:col-span-2">
                                            <div className={`${SEND_FORM_SECTION_CLASS} p-4 space-y-3`}>
                                                <div className="flex items-center justify-between">
                                                    <span className="text-sm font-medium flex items-center gap-2">
                                                        Template Variables
                                                        {formMetaVariableKeys.length > 0 && (
                                                            <Badge variant="secondary" className="text-xs">{formMetaVariableKeys.length}</Badge>
                                                        )}
                                                        <span className="text-xs text-muted-foreground font-normal">• Meta WhatsApp template</span>
                                                    </span>
                                                </div>
                                                {formMetaVariableKeys.length === 0 ? (
                                                    <p className="text-xs text-muted-foreground">This template has no variables.</p>
                                                ) : (
                                                    <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                                        {formMetaVariableKeys.map((k) => {
                                                            const currentVal = formMetaVars[k] || '';
                                                            return (
                                                                <div key={k} className="space-y-1">
                                                                    <Label className="text-xs text-muted-foreground">
                                                                        <code className="bg-muted px-1 rounded mr-1">{`{{${k}}}`}</code>
                                                                    </Label>
                                                                    <Input
                                                                        value={currentVal}
                                                                        onChange={(e) => setFormMetaVars((d) => ({ ...d, [k]: e.target.value }))}
                                                                        placeholder={`Value for {{${k}}}`}
                                                                        className={currentVal ? '' : 'text-muted-foreground'}
                                                                    />
                                                                </div>
                                                            );
                                                        })}
                                                    </div>
                                                )}
                                                {formMetaPreviewOpen && (
                                                    <div className="pt-2 flex justify-center">
                                                        <WhatsAppPreview
                                                            body={getMetaTemplateBody(formSelectedMetaTemplate)}
                                                            variables={formMetaVars}
                                                            header={formSelectedMetaTemplate.name}
                                                        />
                                                    </div>
                                                )}
                                            </div>
                                        </div>
                                    )}

                                    {/* Webhook Targets Selection */}
                                    {formData.channel === 'webhook' && (
                                        webhooks && Object.keys(webhooks).length > 0 ? (
                                            <div className="space-y-2 md:col-span-2">
                                                <Label>Saved webhook providers (select one or more)</Label>
                                                <WebhookTargetSelect
                                                    targets={Object.keys(webhooks)}
                                                    value={selectedTargets}
                                                    onChange={setSelectedTargets}
                                                />
                                                <p className="text-xs text-muted-foreground">
                                                    If multiple providers are selected, a separate notification will be sent to each.
                                                </p>
                                                <WebhookProviderGuidance appId={appId} loading={providersLoading} error={providersError} />
                                            </div>
                                        ) : (
                                            <div className="md:col-span-2 rounded-md border border-dashed border-border bg-muted/30 p-4 text-center">
                                                <WebhookProviderGuidance appId={appId} empty loading={providersLoading} error={providersError} />
                                            </div>
                                        )
                                    )}

                                    {/* WhatsApp Media Upload */}
                                    {formData.channel === 'whatsapp' && (
                                        <div className="space-y-4 md:col-span-2">
                                            <div className="space-y-2">
                                                <Label>Media Attachment (optional)</Label>
                                                <div className="space-y-3">
                                                    {mediaFiles.length < 5 && (
                                                        <label
                                                            htmlFor="mediaUpload"
                                                            className="flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-border bg-muted/30 p-6 cursor-pointer hover:bg-muted/50 transition-colors"
                                                        >
                                                            <UploadCloud className="h-8 w-8 text-muted-foreground" />
                                                            <span className="text-sm font-medium">Click to upload image or file</span>
                                                            <span className="text-xs text-muted-foreground">
                                                                JPEG, PNG, GIF, WebP, PDF, MP4. Maximum 16 MB (Limit: 5 files)
                                                            </span>
                                                            <input
                                                                multiple
                                                                id="mediaUpload"
                                                                type="file"
                                                                accept="image/jpeg,image/png,image/gif,image/webp,application/pdf,video/mp4"
                                                                className="hidden"
                                                                onChange={async (e) => {
                                                                    await handleFormMediaUpload(Array.from(e.target.files || []));
                                                                }}
                                                            />
                                                        </label>
                                                    )}

                                                    {mediaFiles.map((file, idx) => (
                                                        <div key={idx} className="flex items-center justify-between p-3 rounded-lg border border-border bg-muted/30">
                                                            <div className="flex items-center gap-3">
                                                                <div className="p-2 bg-primary/10 rounded">
                                                                    <UploadCloud className="h-4 w-4 text-primary" />
                                                                </div>
                                                                <div className="min-w-0">
                                                                    <p className="text-sm font-medium truncate max-w-[150px]">{file.name}</p>
                                                                    <p className="text-xs text-muted-foreground truncate max-w-[200px]">{file.url}</p>
                                                                </div>
                                                            </div>
                                                            <Button
                                                                className='bg-red-400/10 hover:bg-red-400/20 text-red-500 border-red-200'
                                                                variant="outline"
                                                                size="sm"
                                                                onClick={() => removeFormMediaAt(idx)}
                                                            >
                                                                <X className="h-3.5 w-3.5" />
                                                            </Button>
                                                        </div>
                                                    ))}
                                                </div>
                                            </div>
                                        </div>
                                    )}

                                    <div className="space-y-2">
                                        <Label htmlFor="advancedPriority">Priority</Label>
                                        <Select
                                            value={formData.priority}
                                            onValueChange={(value) => setFormData({ ...formData, priority: value as any })}
                                        >
                                            <SelectTrigger id="advancedPriority" className={NOTIFICATION_SELECT_CLASS}>
                                                <SelectValue />
                                            </SelectTrigger>
                                            <NotificationOptions>
                                                <SelectItem value="low">Low</SelectItem>
                                                <SelectItem value="normal">Normal</SelectItem>
                                                <SelectItem value="high">High</SelectItem>
                                                <SelectItem value="critical">Critical</SelectItem>
                                            </NotificationOptions>
                                        </Select>
                                    </div>
                                    {digestRules.length > 0 && formData.channel !== 'webhook' && (
                                        <div className="space-y-2">
                                            <Label htmlFor="advancedDigestRule" className="flex items-center gap-1.5">
                                                <Layers className="h-3.5 w-3.5" />
                                                Use digest rule
                                            </Label>
                                            <Select value={advDigestRuleId || '__none__'} onValueChange={v => setAdvDigestRuleId(v === '__none__' ? '' : v)}>
                                                <SelectTrigger id="advancedDigestRule" className={NOTIFICATION_SELECT_CLASS}>
                                                    <SelectValue placeholder="Send immediately (no batching)" />
                                                </SelectTrigger>
                                                <NotificationOptions>
                                                    <SelectItem value="__none__">Send immediately (no batching)</SelectItem>
                                                    {(digestRules || []).filter(r => r.status === 'active' && r.channel === formData.channel).map(r => (
                                                        <SelectItem key={r.id} value={r.id}>
                                                            {r.name} ({r.digest_key}, {r.window})
                                                        </SelectItem>
                                                    ))}
                                                </NotificationOptions>
                                            </Select>
                                            <p className="text-xs text-muted-foreground">Batch notifications for the same user. One digest rule per send.</p>
                                        </div>
                                    )}
                                    {workflows.length > 0 && (
                                        <div className="space-y-2">
                                            <Label htmlFor="sendWorkflow">Trigger workflow after send (optional)</Label>
                                            <Select
                                                value={formData.workflow_trigger_id || 'none'}
                                                onValueChange={(val) => setFormData({ ...formData, workflow_trigger_id: val === 'none' ? '' : val })}
                                            >
                                                <SelectTrigger id="sendWorkflow" className={NOTIFICATION_SELECT_CLASS}>
                                                    <SelectValue placeholder="None" />
                                                </SelectTrigger>
                                                <NotificationOptions>
                                                    <SelectItem value="none">None</SelectItem>
                                                    {workflows.map((w) => (
                                                        <SelectItem key={w.id} value={w.trigger_id} disabled={w.status !== 'active'}>
                                                            {w.name} ({w.trigger_id}){w.status !== 'active' ? ` - ${w.status || 'unavailable'}` : ''}
                                                        </SelectItem>
                                                    ))}
                                                </NotificationOptions>
                                            </Select>
                                            {workflowSendWarning ? (
                                                <p role="alert" className="text-sm text-destructive">{workflowSendWarning}</p>
                                            ) : (
                                                <p className="text-xs text-muted-foreground">Starts when the notification is queued. Available for one subscriber with immediate delivery.</p>
                                            )}
                                        </div>
                                    )}
                                </div>

                                {/* Schedule toggle */}
                                <div className={SEND_FORM_SECTION_CLASS}>
                                    <button
                                        type="button"
                                        className="flex w-full items-center justify-between px-4 py-3 text-sm font-medium hover:bg-muted/50 transition-colors"
                                        onClick={() => {
                                            const next = !advScheduleEnabled;
                                            setAdvScheduleEnabled(next);
                                            if (!next) {
                                                setFormData({ ...formData, scheduled_at: undefined, recurrence: undefined });
                                                setAdvRecurrenceEnabled(false);
                                                setAdvRecurrencePreset('');
                                            }
                                        }}
                                    >
                                        <span className="flex items-center gap-2">
                                            <Clock className="h-4 w-4" />
                                            Schedule for later
                                        </span>
                                        <div className={`w-9 h-5 rounded-full transition-colors ${advScheduleEnabled ? 'bg-primary' : 'bg-muted-foreground/30'} relative`}>
                                            <div className={`absolute top-0.5 h-4 w-4 rounded-full bg-white transition-transform ${advScheduleEnabled ? 'translate-x-4' : 'translate-x-0.5'}`} />
                                        </div>
                                    </button>
                                    {advScheduleEnabled && (
                                        <div className="px-2 sm:px-4 pb-4 pt-1 space-y-4">
                                            <div className="space-y-2">
                                                <Label htmlFor="scheduledAt">Send at</Label>
                                                <Input
                                                    id="scheduledAt"
                                                    type="datetime-local"
                                                    className="min-h-11 min-w-0 w-full max-sm:px-1 max-sm:text-xs"
                                                    required
                                                    min={nowInTimezone(bulkTimezone)}
                                                    value={formData.scheduled_at ? (() => {
                                                        try {
                                                            const d = new Date(formData.scheduled_at);
                                                            if (isNaN(d.getTime())) return '';
                                                            return formatInTimezone(d, bulkTimezone);
                                                        } catch { return ''; }
                                                    })() : ''}
                                                    onChange={(e) => {
                                                        const val = e.target.value;
                                                        const instant = val ? scheduleToISO(val, bulkTimezone) : undefined;
                                                        if (val && !instant) toast.error('This time does not exist in the selected timezone. Choose another time.');
                                                        setFormData({ ...formData, scheduled_at: instant });
                                                    }}
                                                />
                                                <div className="space-y-1">
                                                    <Label htmlFor="advScheduleTz" className="text-xs">Timezone</Label>
                                                    <TimezonePicker
                                                        id="advScheduleTz"
                                                        value={bulkTimezone}
                                                        onChange={setBulkTimezone}
                                                        placeholder="Search timezone..."
                                                    />
                                                </div>
                                            </div>

                                            {/* Recurrence toggle */}
                                            <div className="rounded-md border border-border">
                                                <button
                                                    type="button"
                                                    className="flex min-h-11 w-full items-center justify-between px-3 py-2.5 text-sm hover:bg-muted/50 transition-colors"
                                                    onClick={() => {
                                                        const next = !advRecurrenceEnabled;
                                                        setAdvRecurrenceEnabled(next);
                                                        if (!next) {
                                                            setFormData({ ...formData, recurrence: undefined });
                                                            setAdvRecurrencePreset('');
                                                        }
                                                    }}
                                                >
                                                    <span className="text-sm">Repeat</span>
                                                    <div className={`w-9 h-5 rounded-full transition-colors ${advRecurrenceEnabled ? 'bg-primary' : 'bg-muted-foreground/30'} relative`}>
                                                        <div className={`absolute top-0.5 h-4 w-4 rounded-full bg-white transition-transform ${advRecurrenceEnabled ? 'translate-x-4' : 'translate-x-0.5'}`} />
                                                    </div>
                                                </button>
                                                {advRecurrenceEnabled && (
                                                    <div className="px-3 pb-3 pt-1 space-y-3">
                                                        <div className="space-y-2">
                                                            <Label htmlFor="advRepeatFrequency" className="text-xs text-muted-foreground">Frequency</Label>
                                                            <Select
                                                                value={advRecurrencePreset}
                                                                onValueChange={(val) => {
                                                                    setAdvRecurrencePreset(val);
                                                                    const preset = recurrencePresets.find(p => p.value === val);
                                                                    if (preset) {
                                                                        setFormData({
                                                                            ...formData,
                                                                            recurrence: {
                                                                                ...formData.recurrence || { cron_expression: '' },
                                                                                cron_expression: preset.cron,
                                                                            }
                                                                        });
                                                                    }
                                                                }}
                                                            >
                                                                <SelectTrigger id="advRepeatFrequency" className={NOTIFICATION_SELECT_CLASS}>
                                                                    <SelectValue placeholder="Select frequency" />
                                                                </SelectTrigger>
                                                                <NotificationOptions>
                                                                    {recurrencePresets.map(p => (
                                                                        <SelectItem key={p.value} value={p.value}>{p.label}</SelectItem>
                                                                    ))}
                                                                </NotificationOptions>
                                                            </Select>
                                                        </div>
                                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                                            <div className="space-y-2">
                                                                <Label htmlFor="recurrenceEnd" className="text-xs text-muted-foreground">Ends at (optional)</Label>
                                                                <Input
                                                                    id="recurrenceEnd"
                                                                    type="datetime-local"
                                                                    className="min-h-11 min-w-0 w-full max-sm:px-1 max-sm:text-xs"
                                                                    min={nowInTimezone(bulkTimezone)}
                                                                    value={formData.recurrence?.end_date ? (() => {
                                                                        try {
                                                                            const d = new Date(formData.recurrence!.end_date!);
                                                                            if (isNaN(d.getTime())) return '';
                                                                            return formatInTimezone(d, bulkTimezone);
                                                                        } catch { return ''; }
                                                                    })() : ''}
                                                                    onChange={(e) => {
                                                                        const val = e.target.value;
                                                                        setFormData({
                                                                            ...formData,
                                                                            recurrence: {
                                                                                ...formData.recurrence || { cron_expression: '' },
                                                                                // Empty string marks an invalid time. Only an intentional clear removes the limit.
                                                                                end_date: val ? (scheduleToISO(val, bulkTimezone) ?? '') : undefined
                                                                            }
                                                                        });
                                                                    }}
                                                                />
                                                                {formData.recurrence?.end_date === '' && (
                                                                    <div role="alert" className="text-sm text-destructive">
                                                                        This time does not exist in the selected timezone. Choose another time or
                                                                        <Button type="button" variant="link" className="min-h-11 px-1" onClick={() => setFormData({
                                                                            ...formData,
                                                                            recurrence: { ...formData.recurrence!, end_date: undefined },
                                                                        })}>Remove end date</Button>
                                                                    </div>
                                                                )}
                                                            </div>
                                                            <div className="space-y-2">
                                                                <Label htmlFor="recurrenceCount" className="text-xs text-muted-foreground">Max occurrences (optional)</Label>
                                                                <Input
                                                                    id="recurrenceCount"
                                                                    type="number"
                                                                    min={1}
                                                                    step={1}
                                                                    className="min-h-11"
                                                                    value={formData.recurrence?.count ?? ''}
                                                                    onChange={(e) => setFormData({
                                                                        ...formData,
                                                                        recurrence: {
                                                                            ...formData.recurrence || { cron_expression: '' },
                                                                            count: e.target.value === '' ? undefined : e.target.valueAsNumber
                                                                        }
                                                                    })}
                                                                    placeholder="e.g. 10"
                                                                />
                                                            </div>
                                                        </div>
                                                    </div>
                                                )}
                                            </div>
                                        </div>
                                    )}
                                </div>

                                {/* Rich Content Editor — visible for any channel whose provider can carry attachments / rich blocks. */}
                                {ATTACHMENT_CAPABLE_CHANNELS.includes(formData.channel) && (
                                    <div className="space-y-3 border-t border-border/50 pt-4 mt-2">
                                        <RichContentEditor value={advRichContent} onChange={handleAdvRichContentChange} apiKey={apiKey} />
                                    </div>
                                )}

                                <div className="flex justify-end mt-6">
                                    <div className="flex max-w-full flex-wrap justify-end gap-2 [&>button]:min-h-11 max-sm:w-full max-sm:[&>button]:flex-1 max-sm:[&>button:last-child]:basis-full">
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={() => {
                                                if (formSelectedMetaTemplate) {
                                                    setFormMetaPreviewOpen((v) => !v);
                                                } else {
                                                    renderSendPreview('advanced');
                                                }
                                            }}
                                            disabled={
                                                !formSelectedMetaTemplate &&
                                                (!!activePreviews[formData.template_id || '']?.loading || !formData.template_id)
                                            }
                                        >
                                            <Eye className="h-4 w-4 mr-1" />
                                            {formSelectedMetaTemplate
                                                    ? (formMetaPreviewOpen ? 'Hide Preview' : 'Preview')
                                                    : ((formData.template_id && activePreviews[formData.template_id]?.loading) ? 'Rendering...' : 'Preview')}
                                        </Button>
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={() => {
                                                resetAdvRichContent();
                                                setFormData(createEmptyForm());
                                                setSelectedUsers([]);
                                                setSelectedTargets([]);
                                                setDataInput('');
                                                clearFormMedia();
                                            }}
                                        >
                                            Reset
                                        </Button>
                                        <Button type="submit" className="min-h-11" disabled={advSending || !!workflowSendWarning} aria-busy={advSending}>
                                            {advSending ? 'Sending...' : advScheduleEnabled ? 'Schedule Notification' : 'Send Notification'}
                                        </Button>
                                    </div>
                                </div>
                            </form>
                        </TabsContent>

                        {/* ── Broadcast Tab ── */}
                        <TabsContent value="broadcast">
                            <Card className="border-border/80 bg-card/40">
                                <CardHeader>
                                    <CardTitle className="text-lg">Broadcast Notification</CardTitle>
                                    <p className="text-sm text-muted-foreground mt-1 break-words">{broadcastWorkflowTriggerId ? 'Run a workflow for' : 'Send a notification to'} {broadcastAudience}.</p>
                                </CardHeader>
                                <CardContent>
                                    <form onSubmit={handleBroadcastSubmit} className="space-y-4">
                                        <div className="rounded-md border border-amber-300/60 bg-amber-100/40 px-3 py-2 text-xs text-amber-900 dark:text-amber-200">
                                            Broadcast impacts every recipient matched by this app or topic filter. Use Quick Send or Bulk Send for saved webhook providers.
                                        </div>
                                        <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                                            <div className="space-y-2">
                                                <Label htmlFor="broadcastChannel">Channel</Label>
                                                <Select
                                                    value={formData.channel === 'webhook' ? '' : formData.channel}
                                                    onValueChange={(val) => {
                                                        const next = val as any;
                                                        const currentTemplate = templates.find(t => t.id === formData.template_id);
                                                        const shouldClearTemplate = currentTemplate && currentTemplate.channel !== next;
                                                        setFormData({
                                                            ...formData,
                                                            channel: next,
                                                            template_id: shouldClearTemplate ? '' : formData.template_id,
                                                        });
                                                        if (shouldClearTemplate) setDataInput('');
                                                        if (next !== 'webhook') {
                                                            setSelectedTargets([]);
                                                        }
                                                        if (next !== 'whatsapp') {
                                                            clearFormMedia();
                                                        }
                                                    }}
                                                >
                                                    <SelectTrigger id="broadcastChannel" className={NOTIFICATION_SELECT_CLASS}>
                                                        <SelectValue placeholder="Choose a broadcast channel" />
                                                    </SelectTrigger>
                                                    <NotificationOptions>
                                                        <SelectItem value="email">Email</SelectItem>
                                                        {/* <SelectItem value="push">Push</SelectItem>
                                                        */}
                                                        <SelectItem value="sms">SMS</SelectItem>
                                                        <SelectItem value="whatsapp" disabled>WhatsApp (Upcoming)</SelectItem>
                                                        <SelectItem value="in_app">In-App</SelectItem>
                                                        <SelectItem value="sse">SSE</SelectItem>
                                                    </NotificationOptions>
                                                </Select>
                                                {formData.channel === 'webhook' && (
                                                    <p role="alert" className="text-sm text-destructive">
                                                        Webhook endpoints are available in Bulk Send. Choose a broadcast channel to continue here.
                                                    </p>
                                                )}
                                            </div>
                                            <div className="space-y-2">
                                                <Label htmlFor="broadcastTemplate">Template</Label>
                                                <Select
                                                    value={formData.template_id || ''}
                                                    onValueChange={(val) => {

                                                        if (isMetaSelection(val)) {
                                                            const tpl = findMetaTemplate(val);
                                                            setFormData({ ...formData, template_id: val });
                                                            const seed: Record<string, string> = {};
                                                            const keys = extractVariablesFromMetaTemplate(tpl);
                                                            for (const k of keys) seed[k] = '';
                                                            setFormMetaVars(seed);
                                                            setFormMetaPreviewOpen(false);
                                                            setDataInput('');
                                                            return;
                                                        }
                                                        setFormData({ ...formData, template_id: val });
                                                        setFormMetaVars({});
                                                        setFormMetaPreviewOpen(false);
                                                        const selected = templates.find(t => t.id === val);
                                                        const sample = getSampleData(selected);
                                                        if (Object.keys(sample).length > 0) {
                                                            setDataInput(JSON.stringify(sample, null, 2));
                                                        } else {
                                                            setDataInput('');
                                                        }
                                                    }}
                                                >
                                                    <SelectTrigger id="broadcastTemplate" className={NOTIFICATION_SELECT_CLASS}>
                                                        <SelectValue placeholder="Select a template" />
                                                    </SelectTrigger>
                                                    <NotificationOptions>
                                                        {filteredTemplates.length === 0 && !(formData.channel === 'whatsapp' && (metaApproved.length > 0)) ? (
                                                            <div className="px-2 py-3 text-sm text-muted-foreground text-center">No templates for {formData.channel}</div>
                                                        ) : (
                                                            filteredTemplates.map(t => (
                                                                <SelectItem key={t.id} value={t.id}>{t.name}</SelectItem>
                                                            ))
                                                        )}

                                                        {formData.channel === 'whatsapp' && metaApproved.length > 0 && (
                                                            <>
                                                                <div className="px-2 py-1.5 text-xs font-semibold text-muted-foreground border-t mt-1 pt-1">Meta WhatsApp Templates</div>
                                                                {metaApproved.map(t => (
                                                                    <SelectItem key={t.name} value={`meta:${t.name}`}>
                                                                        {t.name}
                                                                    </SelectItem>
                                                                ))}
                                                            </>
                                                        )}
                                                    </NotificationOptions>
                                                </Select>
                                            </div>
                                            <div className="space-y-2">
                                                <Label htmlFor="broadcastPriority">Priority</Label>
                                                <Select
                                                    value={formData.priority}
                                                    onValueChange={(val) => setFormData({ ...formData, priority: val as any })}
                                                >
                                                    <SelectTrigger id="broadcastPriority" className={NOTIFICATION_SELECT_CLASS}>
                                                        <SelectValue />
                                                    </SelectTrigger>
                                                    <NotificationOptions>
                                                        <SelectItem value="low">Low</SelectItem>
                                                        <SelectItem value="normal">Normal</SelectItem>
                                                        <SelectItem value="high">High</SelectItem>
                                                        <SelectItem value="critical">Critical</SelectItem>
                                                    </NotificationOptions>
                                                </Select>
                                            </div>
                                            {digestRules.length > 0 && formData.channel !== 'webhook' && (
                                                <div className="space-y-2">
                                                    <Label htmlFor="broadcastDigestRule" className="flex items-center gap-1.5">
                                                        <Layers className="h-3.5 w-3.5" />
                                                        Use digest rule
                                                    </Label>
                                                    <Select value={broadcastDigestRuleId || '__none__'} onValueChange={v => setBroadcastDigestRuleId(v === '__none__' ? '' : v)}>
                                                        <SelectTrigger id="broadcastDigestRule" className={NOTIFICATION_SELECT_CLASS}>
                                                            <SelectValue placeholder="Send immediately (no batching)" />
                                                        </SelectTrigger>
                                                        <NotificationOptions>
                                                            <SelectItem value="__none__">Send immediately (no batching)</SelectItem>
                                                            {(digestRules || []).filter(r => r.status === 'active' && r.channel === formData.channel).map(r => (
                                                                <SelectItem key={r.id} value={r.id}>
                                                                    {r.name} ({r.digest_key}, {r.window})
                                                                </SelectItem>
                                                            ))}
                                                        </NotificationOptions>
                                                    </Select>
                                                    <p className="text-xs text-muted-foreground">Batch notifications per user. One digest rule per broadcast.</p>
                                                </div>
                                            )}
                                        </div>

                                        {formVariables.length > 0 && (
                                            <div className={`${SEND_FORM_SECTION_CLASS} p-4 space-y-3`}>
                                                <div className="flex items-center gap-2">
                                                    <span className="text-sm font-medium">Template Variables</span>
                                                    <Badge variant="secondary" className="text-xs">{formVariables.length}</Badge>
                                                </div>
                                                {formVariables.length <= 2 ? (
                                                    <>
                                                        <p className="text-xs text-muted-foreground">Fill variables directly here, or use <strong>Preview</strong> to edit in the preview panel.</p>
                                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                                            {formVariables.map((v) => {
                                                                const currentVal = parsedFormData[v] || '';
                                                                const isDateVar = v.toLowerCase() === 'date';
                                                                return (
                                                                    <div key={v} className="space-y-1">
                                                                        <Label className="text-xs text-muted-foreground">{v}</Label>
                                                                        {isDateVar ? (
                                                                            <Input
                                                                                type="date"
                                                                                value={toISODateOnly(currentVal)}
                                                                                onChange={(e) => updateFormDataVariable(v, formatDateForTemplate(e.target.value))}
                                                                            />
                                                                        ) : (
                                                                            <Input
                                                                                value={currentVal}
                                                                                onChange={(e) => updateFormDataVariable(v, e.target.value)}
                                                                                placeholder={v}
                                                                            />
                                                                        )}
                                                                    </div>
                                                                );
                                                            })}
                                                        </div>
                                                    </>
                                                ) : (
                                                    <p className="text-xs text-muted-foreground">This template has more than 2 variables. Fill values through the <strong>Preview</strong> panel.</p>
                                                )}
                                            </div>
                                        )}

                                        {/* Meta WhatsApp Template variables + inline WhatsApp preview */}
                                        {formSelectedMetaTemplate && (
                                            <div className={`${SEND_FORM_SECTION_CLASS} p-4 space-y-3`}>
                                                <div className="flex items-center justify-between">
                                                    <span className="text-sm font-medium flex items-center gap-2">
                                                        Template Variables
                                                        {formMetaVariableKeys.length > 0 && (
                                                            <Badge variant="secondary" className="text-xs">{formMetaVariableKeys.length}</Badge>
                                                        )}
                                                        <span className="text-xs text-muted-foreground font-normal">• Meta WhatsApp template</span>
                                                    </span>
                                                </div>
                                                {formMetaVariableKeys.length === 0 ? (
                                                    <p className="text-xs text-muted-foreground">This template has no variables.</p>
                                                ) : (
                                                    <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                                        {formMetaVariableKeys.map((k) => {
                                                            const currentVal = formMetaVars[k] || '';
                                                            return (
                                                                <div key={k} className="space-y-1">
                                                                    <Label className="text-xs text-muted-foreground">
                                                                        <code className="bg-muted px-1 rounded mr-1">{`{{${k}}}`}</code>
                                                                    </Label>
                                                                    <Input
                                                                        value={currentVal}
                                                                        onChange={(e) => setFormMetaVars((d) => ({ ...d, [k]: e.target.value }))}
                                                                        placeholder={`Value for {{${k}}}`}
                                                                        className={currentVal ? '' : 'text-muted-foreground'}
                                                                    />
                                                                </div>
                                                            );
                                                        })}
                                                    </div>
                                                )}
                                                {formMetaPreviewOpen && (
                                                    <div className="pt-2 flex justify-center">
                                                        <WhatsAppPreview
                                                            body={getMetaTemplateBody(formSelectedMetaTemplate)}
                                                            variables={formMetaVars}
                                                            header={formSelectedMetaTemplate.name}
                                                        />
                                                    </div>
                                                )}
                                            </div>
                                        )}

                                        {formData.channel === 'whatsapp' && (
                                            <div className="space-y-4">
                                                <div className="space-y-2">
                                                    <Label>Media Attachment (optional)</Label>
                                                    <div className="space-y-3">
                                                        {mediaFiles.length < 5 && (
                                                            <label
                                                                htmlFor="broadcastMediaUpload"
                                                                className="flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-border bg-muted/30 p-6 cursor-pointer hover:bg-muted/50 transition-colors"
                                                            >
                                                                <UploadCloud className="h-8 w-8 text-muted-foreground" />
                                                                <span className="text-sm font-medium">Click to upload image or file</span>
                                                                <span className="text-xs text-muted-foreground">JPEG, PNG, GIF, WebP, PDF, MP4. Maximum 16 MB (Limit: 5 files)</span>
                                                                <input
                                                                    multiple
                                                                    id="broadcastMediaUpload"
                                                                    type="file"
                                                                    accept="image/jpeg,image/png,image/gif,image/webp,application/pdf,video/mp4"
                                                                    className="hidden"
                                                                    onChange={async (e) => {
                                                                        await handleFormMediaUpload(Array.from(e.target.files || []));
                                                                    }}
                                                                />
                                                            </label>
                                                        )}

                                                        {mediaFiles.map((file, idx) => (
                                                            <div key={idx} className="flex items-center justify-between p-3 rounded-lg border border-border bg-muted/30">
                                                                <div className="flex items-center gap-3">
                                                                    <div className="p-2 bg-primary/10 rounded">
                                                                        <UploadCloud className="h-4 w-4 text-primary" />
                                                                    </div>
                                                                    <div className="min-w-0">
                                                                        <p className="text-sm font-medium truncate max-w-[150px]">{file.name}</p>
                                                                        <p className="text-xs text-muted-foreground truncate max-w-[200px]">{file.url}</p>
                                                                    </div>
                                                                </div>
                                                                <Button
                                                                    className="bg-red-400/10 hover:bg-red-400/20 text-red-500 border-red-200"
                                                                    variant="outline"
                                                                    size="sm"
                                                                    onClick={() => removeFormMediaAt(idx)}
                                                                >
                                                                    <X className="h-3.5 w-3.5" />
                                                                </Button>
                                                            </div>
                                                        ))}
                                                    </div>
                                                </div>
                                            </div>
                                        )}

                                        {workflows.length > 0 && (
                                            <div className="space-y-2">
                                                <Label htmlFor="broadcastWorkflow">Trigger workflow (optional)</Label>
                                                <Select
                                                    value={broadcastWorkflowTriggerId || 'none'}
                                                    onValueChange={(val) => setBroadcastWorkflowTriggerId(val === 'none' ? '' : val)}
                                                >
                                                    <SelectTrigger id="broadcastWorkflow" className={NOTIFICATION_SELECT_CLASS}>
                                                        <SelectValue placeholder="Send notifications (no workflow)" />
                                                    </SelectTrigger>
                                                    <NotificationOptions>
                                                        <SelectItem value="none">Send notifications (no workflow)</SelectItem>
                                                        {workflows.map((w) => (
                                                            <SelectItem key={w.id} value={w.trigger_id ?? w.id} disabled={w.status !== 'active'}>
                                                                {w.name} ({w.trigger_id}){w.status !== 'active' ? ` - ${w.status || 'unavailable'}` : ''}
                                                            </SelectItem>
                                                        ))}
                                                    </NotificationOptions>
                                                </Select>
                                                <p className="text-xs text-muted-foreground">When set, runs the workflow for each recipient instead of sending a single notification.</p>
                                            </div>
                                        )}

                                        {topics.length > 0 && (
                                            <div className="space-y-2">
                                                <Label htmlFor="broadcastTopic">Limit to topic (optional)</Label>
                                                <Select
                                                    value={broadcastTopicKey || 'all'}
                                                    onValueChange={(val) => setBroadcastTopicKey(val === 'all' ? '' : val)}
                                                >
                                                    <SelectTrigger id="broadcastTopic" className={NOTIFICATION_SELECT_CLASS}>
                                                        <SelectValue placeholder="All users" />
                                                    </SelectTrigger>
                                                    <NotificationOptions>
                                                        <SelectItem value="all">All users</SelectItem>
                                                        {topics.map((t) => (
                                                            <SelectItem key={t.id} value={t.key ?? t.id}>{t.name} ({t.key})</SelectItem>
                                                        ))}
                                                    </NotificationOptions>
                                                </Select>
                                                <p className="text-xs text-muted-foreground">When set, only subscribers of this topic receive the broadcast or workflow.</p>
                                            </div>
                                        )}

                                        {/* Schedule toggle */}
                                        <div className={SEND_FORM_SECTION_CLASS}>
                                            <button
                                                type="button"
                                                className="flex w-full items-center justify-between px-4 py-3 text-sm font-medium hover:bg-muted/50 transition-colors"
                                                onClick={() => {
                                                    const next = !broadcastScheduleEnabled;
                                                    setBroadcastScheduleEnabled(next);
                                                    if (!next) setBroadcastScheduledAt(undefined);
                                                }}
                                            >
                                                <span className="flex items-center gap-2">
                                                    <Clock className="h-4 w-4" />
                                                    Schedule for later
                                                </span>
                                                <div className={`w-9 h-5 rounded-full transition-colors ${broadcastScheduleEnabled ? 'bg-primary' : 'bg-muted-foreground/30'} relative`}>
                                                    <div className={`absolute top-0.5 h-4 w-4 rounded-full bg-white transition-transform ${broadcastScheduleEnabled ? 'translate-x-4' : 'translate-x-0.5'}`} />
                                                </div>
                                            </button>
                                            {broadcastScheduleEnabled && broadcastWorkflowTriggerId && (
                                                <p role="alert" className="px-4 pb-3 text-sm text-destructive">
                                                    Workflow broadcasts run immediately. Turn off scheduling to run now, or remove the workflow to schedule a notification.
                                                </p>
                                            )}
                                            {broadcastScheduleEnabled && (
                                                <div className="px-2 sm:px-4 pb-4 pt-1 space-y-2">
                                                    <Label htmlFor="broadcastScheduled">Send at</Label>
                                                    <Input
                                                        id="broadcastScheduled"
                                                        type="datetime-local"
                                                        className="min-h-11 min-w-0 w-full max-sm:px-1 max-sm:text-xs"
                                                        required
                                                        min={nowInTimezone(broadcastTimezone)}
                                                        value={broadcastScheduledAt ? (() => {
                                                            try {
                                                                const d = new Date(broadcastScheduledAt);
                                                                if (isNaN(d.getTime())) return '';
                                                                return formatInTimezone(d, broadcastTimezone);
                                                            } catch { return ''; }
                                                        })() : ''}
                                                        onChange={(e) => {
                                                            const val = e.target.value;
                                                            const instant = val ? scheduleToISO(val, broadcastTimezone) : undefined;
                                                            if (val && !instant) toast.error('This time does not exist in the selected timezone. Choose another time.');
                                                            setBroadcastScheduledAt(instant);
                                                        }}
                                                    />
                                                    <div className="space-y-1">
                                                        <Label htmlFor="broadcastScheduleTz" className="text-xs">Timezone</Label>
                                                        <TimezonePicker
                                                            id="broadcastScheduleTz"
                                                            value={broadcastTimezone}
                                                            onChange={setBroadcastTimezone}
                                                            placeholder="Search timezone..."
                                                        />
                                                    </div>
                                                </div>
                                            )}
                                        </div>

                                        {/* Rich Content Editor — reused for Broadcast. Gated on the
                                            selected channel's provider capability. Uses the shared
                                            advRichContent state so the existing handleBroadcastSubmit
                                            spread of richContentToPayload(advRichContent) just works. */}
                                        {ATTACHMENT_CAPABLE_CHANNELS.includes(formData.channel) && (
                                            <div className="space-y-3 border-t border-border/50 pt-4 mt-2">
                                                <RichContentEditor value={advRichContent} onChange={handleAdvRichContentChange} apiKey={apiKey} />
                                            </div>
                                        )}

                                        <CostEstimate
                                            rates={ratesError ? null : billingRates} usage={billingUsage} billingEnabled={billingEnabled} loading={ratesLoading || billingLoading}
                                            channel={formData.channel} workflow={!!broadcastWorkflowTriggerId}
                                        />
                                        <div className="flex justify-end pt-2">
                                            <div className="flex max-w-full flex-wrap justify-end gap-2 [&>button]:min-h-11 max-sm:w-full max-sm:[&>button]:flex-1 max-sm:[&>button:last-child]:basis-full">
                                                <Button
                                                    type="button"
                                                    variant="outline"
                                                    onClick={() => {
                                                        if (formSelectedMetaTemplate) {
                                                            setFormMetaPreviewOpen((v) => !v);
                                                        } else {
                                                            renderSendPreview('broadcast');
                                                        }
                                                    }}
                                                    disabled={
                                                        !formSelectedMetaTemplate &&
                                                        (!!activePreviews[formData.template_id || '']?.loading || !formData.template_id)
                                                    }
                                                >
                                                    <Eye className="h-4 w-4 mr-1" />
                                                    {formSelectedMetaTemplate
                                                            ? (formMetaPreviewOpen ? 'Hide Preview' : 'Preview')
                                                            : ((formData.template_id && activePreviews[formData.template_id]?.loading) ? 'Rendering...' : 'Preview')}
                                                </Button>
                                                <Button
                                                    type="submit"
                                                    className="bg-orange-600 hover:bg-orange-700 text-white"
                                                    disabled={isSubmitting || broadcastBlocked}
                                                >
                                                    {isSubmitting ? 'Processing...' : broadcastScheduleEnabled ? 'Schedule Broadcast' : 'Send Broadcast'}
                                                </Button>
                                            </div>
                                        </div>

                                        {broadcastOutcome && <p role="status" aria-label="Broadcast outcome" className="mt-3 text-sm text-amber-900 dark:text-amber-200 [overflow-wrap:anywhere]">{broadcastOutcome}</p>}
                                        {confirmingBroadcast && !broadcastBlocked && (
                                            <div className="mt-4 p-4 border-2 border-orange-400 bg-card rounded-lg shadow-sm text-center animate-in fade-in zoom-in duration-200">
                                                <h4 className="font-bold text-foreground mb-2">⚠️ Confirm Broadcast</h4>
                                                <p className="text-sm text-foreground mb-4 break-words">{broadcastWorkflowTriggerId ? 'Run this workflow now for' : 'Send this notification to'} {broadcastAudience}?<br />Messages already delivered cannot be recalled.</p>
                                                <div className="flex flex-col justify-center gap-3 sm:flex-row sm:flex-wrap">
                                                    <Button
                                                        variant="outline"
                                                        className="min-h-11"
                                                        onClick={() => setConfirmingBroadcast(false)}
                                                        type="button"
                                                        disabled={isSubmitting}
                                                    >
                                                        Cancel
                                                    </Button>
                                                    <Button
                                                        className="min-h-11 bg-orange-800 text-white hover:bg-orange-900"
                                                        onClick={executeBroadcast}
                                                        type="button"
                                                        disabled={isSubmitting || broadcastBlocked}
                                                    >
                                                        {isSubmitting ? 'Sending...' : 'Yes, Broadcast'}
                                                    </Button>
                                                </div>
                                            </div>
                                        )}
                                    </form>
                                </CardContent>
                            </Card>
                        </TabsContent>
                    </Tabs>
                )}

                {batchOutcome && (
                    <section aria-label="Batch CSV result" className="mt-4 rounded-lg border border-border p-4">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <p role="status" className="text-sm font-medium">
                                {batchOutcome.sent} of {batchOutcome.total} notifications accepted.
                            </p>
                            <Button type="button" variant="outline" size="sm" className="min-h-11" onClick={() => setBatchOutcome(null)}>
                                Dismiss batch result
                            </Button>
                        </div>
                        {batchOutcome.rejectedRows.length > 0 ? (
                            <>
                                <p className="text-sm text-muted-foreground">These data rows were rejected. Row numbering starts below the CSV header.</p>
                                <ul aria-label="Rejected CSV data rows" tabIndex={0} className="mt-2 max-h-40 list-disc overflow-y-auto pl-5 text-sm">
                                    {batchOutcome.rejectedRows.map(row => <li key={row}>Row {row}</li>)}
                                </ul>
                                <p className="mt-2 text-sm text-muted-foreground">Correct and resend only the rejected rows.</p>
                            </>
                        ) : (
                            <p className="text-sm text-muted-foreground">The response did not identify rejected rows. Check history before sending again.</p>
                        )}
                    </section>
                )}

                <div className="flex flex-col items-start gap-3 mt-6 mb-3 sm:flex-row sm:items-center sm:justify-between">
                    <div className="min-w-0">
                        <h3 className="text-lg font-semibold">Notification History</h3>
                        <p className="text-xs text-muted-foreground mt-0.5">
                            Scheduled broadcasts appear here. Each recipient gets a row. Use <strong>Scheduled</strong> to see items waiting to be sent. Queued means accepted; check delivery status. <a href="/docs/notifications" className="flex min-h-11 w-fit max-w-full items-center underline">API guide</a>
                        </p>
                    </div>
                    <Tabs
                        value={filters.status === 'pending' ? 'scheduled' : 'all'}
                        onValueChange={v => { setFilters({ ...filters, status: v === 'scheduled' ? 'pending' : undefined }); setPage(1); }}
                    >
                        <TabsList className="h-auto shrink-0">
                            <TabsTrigger ref={filters.status !== 'pending' ? activeHistoryTab : undefined} value="all" className="min-h-11 min-w-11 text-xs">All</TabsTrigger>
                            <TabsTrigger ref={filters.status === 'pending' ? activeHistoryTab : undefined} value="scheduled" className="min-h-11 text-xs flex items-center gap-1">
                                <Clock className="h-3.5 w-3.5" /> Scheduled
                            </TabsTrigger>
                        </TabsList>
                    </Tabs>
                </div>

                {/* Filter Bar */}
                <div role="group" aria-label="Notification history filters" className="grid grid-cols-1 min-[440px]:grid-cols-2 xl:grid-cols-4 gap-3 items-end mb-4 p-3 bg-muted rounded border border-border">
                    <div className="min-w-0 space-y-1">
                        <Label htmlFor="notificationFilterStatus" className="text-xs">Status</Label>
                        <Select value={filters.status || ''} onValueChange={v => { setFilters({ ...filters, status: v || undefined }); setPage(1); }}>
                            <SelectTrigger id="notificationFilterStatus" className={NOTIFICATION_SELECT_CLASS}>
                                <SelectValue placeholder="All" />
                            </SelectTrigger>
                            <NotificationOptions>
                                <SelectItem value="all">All</SelectItem>
                                <SelectItem value="pending">Scheduled / Pending</SelectItem>
                                <SelectItem value="queued">Queued</SelectItem>
                                <SelectItem value="digested">Digested (batched)</SelectItem>
                                <SelectItem value="processing">Processing</SelectItem>
                                <SelectItem value="sent">Sent</SelectItem>
                                <SelectItem value="delivered">Delivered</SelectItem>
                                <SelectItem value="failed">Failed</SelectItem>
                                <SelectItem value="read">Read</SelectItem>
                            </NotificationOptions>
                        </Select>
                    </div>
                    <div className="min-w-0 space-y-1">
                        <Label htmlFor="notificationFilterChannel" className="text-xs">Channel</Label>
                        <Select value={filters.channel || ''} onValueChange={v => { setFilters({ ...filters, channel: v || undefined }); setPage(1); }}>
                            <SelectTrigger id="notificationFilterChannel" className={NOTIFICATION_SELECT_CLASS}>
                                <SelectValue placeholder="All" />
                            </SelectTrigger>
                            <NotificationOptions>
                                <SelectItem value="all">All</SelectItem>
                                <SelectItem value="email">Email</SelectItem>
                                {/* <SelectItem value="push">Push</SelectItem>
                                */}
                                <SelectItem value="sms">SMS</SelectItem>
                                <SelectItem value="whatsapp">WhatsApp</SelectItem>
                                <SelectItem value="webhook">Webhook</SelectItem>
                                <SelectItem value="in_app">In-App</SelectItem>
                                <SelectItem value="sse">SSE</SelectItem>
                            </NotificationOptions>
                        </Select>
                    </div>
                    <div className="min-w-0 space-y-1">
                        <Label htmlFor="notificationFilterFrom" className="text-xs">From date (UTC)</Label>
                        <Input id="notificationFilterFrom" type="date" className="w-full min-w-0 min-h-11 text-xs" value={filters.from || ''} onChange={e => { setFilters({ ...filters, from: e.target.value || undefined }); setPage(1); }} />
                    </div>
                    <div className="min-w-0 space-y-1">
                        <Label htmlFor="notificationFilterTo" className="text-xs">To date (UTC)</Label>
                        <Input id="notificationFilterTo" type="date" className="w-full min-w-0 min-h-11 text-xs" value={filters.to || ''} onChange={e => { setFilters({ ...filters, to: e.target.value || undefined }); setPage(1); }} />
                    </div>
                    {(filters.status || filters.channel || filters.from || filters.to) && (
                        <Button variant="ghost" size="sm" className="min-h-11 text-xs min-[440px]:col-span-full xl:col-start-5 xl:col-end-auto" onClick={() => { setFilters({}); setPage(1); }}>
                            Clear Filters
                        </Button>
                    )}
                </div>

                {
                    historyLoading ? (
                        <div role="status" className="py-8 text-center text-sm">Loading notifications...</div>
                    ) : historyError ? (
                        <div role="alert" className="space-y-2 py-8 text-center text-sm">
                            <p>Could not load notification history. Your filters are unchanged.</p>
                            <Button type="button" variant="outline" className="min-h-11" onClick={retryHistory}>Retry history</Button>
                        </div>
                    ) : notifications.length === 0 ? (
                        <div className="text-center py-8">
                            <p className="text-muted-foreground text-sm">No notification history found.</p>
                            {filters.status === 'pending' && (
                                <p className="text-xs text-muted-foreground mt-2 max-w-md mx-auto">
                                    Scheduled items appear here until they&#39;re sent. If you just scheduled a broadcast, each recipient will show as a row. Already-sent items appear under <strong>All</strong>.
                                </p>
                            )}
                        </div>
                    ) : (
                        <>
                            {canWrite && <div className="flex flex-wrap items-center gap-2 px-3 py-2 mb-2 bg-muted/60 border border-border rounded-lg">
                                <span className="w-full text-sm font-medium text-foreground sm:w-auto sm:mr-2">
                                    {selectedIds.size > 0 ? `${selectedIds.size} selected` : 'Select rows to enable bulk actions'}
                                </span>
                                <Button variant="outline" size="sm" className="min-h-11" onClick={handleBulkMarkRead} disabled={bulkActing || !notifications.some(item => selectedIds.has(item.notification_id) && item.user_id && (item.status === 'sent' || item.status === 'delivered'))}>
                                    <CheckSquare className="h-3.5 w-3.5 mr-1.5" />
                                    Mark Read
                                </Button>
                                <Button variant="outline" size="sm" className="min-h-11" onClick={handleBulkArchive} disabled={bulkActing || selectedIds.size === 0}>
                                    <Archive className="h-3.5 w-3.5 mr-1.5" />
                                    Bulk Archive
                                </Button>
                                <Button variant="outline" size="sm" onClick={handleCancelSelected} disabled={bulkActing || selectedIds.size === 0} className="min-h-11 text-red-600 hover:text-red-700 hover:bg-red-50">
                                    <XCircle className="h-3.5 w-3.5 mr-1.5" />
                                    Cancel Batch
                                </Button>
                                {selectedIds.size > 0 && (
                                    <Button variant="ghost" size="sm" className="min-h-11" onClick={() => setSelectedIds(new Set())}>
                                        <X className="h-3.5 w-3.5 mr-1" />
                                        Clear
                                    </Button>
                                )}
                            </div>}

                            <div className="overflow-x-auto">
                                <Table className="max-lg:block">
                                    <TableHeader className={canWrite ? "max-lg:block" : "max-lg:sr-only"}>
                                        <TableRow className="max-lg:block">
                                            {canWrite && <TableHead className="h-11 w-11 p-0 max-lg:block max-lg:w-full">
                                                <label className="flex size-11 cursor-pointer items-center justify-center max-lg:w-full max-lg:justify-start max-lg:gap-3 max-lg:pl-3.5 [&_[role=checkbox]]:translate-y-0">
                                                    <Checkbox
                                                        aria-label="Select all notifications on this page"
                                                        checked={notifications.length > 0 && selectedIds.size === notifications.length}
                                                        onCheckedChange={toggleSelectAll}
                                                    />
                                                    <span className="lg:hidden">Select page</span>
                                                </label>
                                            </TableHead>}
                                            <TableHead className="hidden lg:table-cell">ID</TableHead>
                                            <TableHead className="hidden lg:table-cell">User</TableHead>
                                            <TableHead className="max-lg:sr-only">Message</TableHead>
                                            <TableHead className="hidden lg:table-cell">Channel</TableHead>
                                            <TableHead className="max-lg:sr-only"><span className="sm:hidden">Delivery</span><span className="hidden sm:inline">Status</span></TableHead>
                                            <TableHead className="hidden lg:table-cell">Scheduled At</TableHead>
                                            <TableHead className="hidden lg:table-cell">Sent At</TableHead>
                                            {canWrite && <TableHead className="w-11 max-lg:sr-only" />}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody className="max-lg:block">
                                        {(notifications || []).map((n) => (
                                            <TableRow
                                                key={n.notification_id}
                                                className="cursor-pointer hover:bg-muted/50 max-lg:grid max-lg:grid-cols-[auto_minmax(0,1fr)_auto] max-lg:items-center max-lg:py-2"
                                                onClick={() => setDetailNotif(n)}
                                            >
                                                {canWrite && <TableCell className="p-0" onClick={e => e.stopPropagation()}>
                                                    <label className="flex size-11 cursor-pointer items-center justify-center [&_[role=checkbox]]:translate-y-0">
                                                        <Checkbox
                                                            aria-label={`Select notification ${notificationLabel(n, templates)} (${n.notification_id})`}
                                                            checked={selectedIds.has(n.notification_id)}
                                                            onCheckedChange={() => toggleSelect(n.notification_id)}
                                                        />
                                                    </label>
                                                </TableCell>}
                                                <TableCell className="hidden lg:table-cell text-xs text-muted-foreground font-mono">{n.notification_id?.substring(0, 8)}...</TableCell>
                                                <TableCell className="text-foreground whitespace-normal [overflow-wrap:anywhere] max-lg:col-span-full max-lg:row-start-3 max-lg:py-1 max-lg:text-balance max-lg:text-xs max-lg:text-muted-foreground">
                                                    {n.user_id ?
                                                        wrapIdentifier(users?.find(u => u.user_id === n.user_id)?.email || n.user_id) :
                                                        <span className="text-muted-foreground italic">Anonymous (Webhook)</span>
                                                    }
                                                </TableCell>
                                                <TableCell className="text-foreground max-lg:col-span-full max-lg:row-start-2 max-lg:py-0">
                                                    <NotificationHistoryTitle item={n} templates={templates} onOpen={setDetailNotif} />
                                                </TableCell>
                                                <TableCell className="hidden lg:table-cell">
                                                    <Badge variant="outline" className="text-xs">
                                                        {n.channel}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell className="max-lg:col-start-2 max-lg:row-start-1 max-lg:flex max-lg:flex-wrap max-lg:items-center max-lg:gap-1 max-lg:whitespace-normal max-lg:px-1">
                                                    <span className="text-xs lg:hidden [overflow-wrap:anywhere]">{n.channel === 'in_app' ? 'In-App' : n.channel}</span>
                                                    <Badge
                                                        variant="outline"
                                                        className={`text-xs uppercase ${getStatusBadgeClass(n.status)}`}
                                                    >
                                                        {n.status}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell className={`lg:table-cell lg:text-sm text-muted-foreground whitespace-normal [overflow-wrap:anywhere] max-lg:col-span-full max-lg:text-xs max-lg:py-1 ${n.scheduled_at ? '' : 'hidden'}`}>
                                                    <span className="lg:hidden">Scheduled </span>
                                                    {n.scheduled_at ? (
                                                        <div className="flex flex-col">
                                                            <span>{new Date(n.scheduled_at).toLocaleString()}</span>
                                                            {n.recurrence && (
                                                                <span className="text-[10px] text-foreground mt-0.5">
                                                                    🔄 {n.recurrence.cron_expression}
                                                                </span>
                                                            )}
                                                        </div>
                                                    ) : (
                                                        <span className="text-muted-foreground">Now</span>
                                                    )}
                                                </TableCell>
                                                <TableCell className={`lg:table-cell lg:text-sm text-muted-foreground whitespace-normal [overflow-wrap:anywhere] max-lg:col-span-full max-lg:text-xs max-lg:py-1 ${n.sent_at ? '' : 'hidden'}`}>
                                                    <span className="lg:hidden">Sent </span>
                                                    {n.sent_at ? new Date(n.sent_at).toLocaleString() : '-'}
                                                </TableCell>
                                                {canWrite && <TableCell onClick={e => e.stopPropagation()} className="space-x-1 max-lg:col-start-3 max-lg:row-start-1 max-lg:flex max-lg:flex-col max-lg:space-x-0 max-lg:p-0">
                                                    {(n.status === 'pending' || n.status === 'queued') && (
                                                        <Button
                                                            variant="ghost"
                                                            size="sm"
                                                            title="Cancel"
                                                            onClick={() => handleCancel(n.notification_id)}
                                                            className="size-11 p-0 text-red-600 hover:text-red-700 hover:bg-red-50"
                                                        >
                                                            <XCircle className="h-3.5 w-3.5" />
                                                        </Button>
                                                    )}
                                                    <NotificationSnoozeActions status={n.status} compact
                                                        onSnooze={hours => handleSnooze(n.notification_id, hours)}
                                                        onUnsnooze={() => handleUnsnooze(n.notification_id)} />
                                                </TableCell>}
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            </div>
                        </>
                    )
                }
                <VerifyPhoneDialog
                    open={isVerifyDialogOpen}
                    onOpenChange={setIsVerifyDialogOpen}
					onVerified={onOwnerPhoneVerified}
                />
                <Pagination
                    currentPage={page}
                    totalItems={totalNotifications}
                    pageSize={pageSize}
                    onPageChange={setPage}
                />

                {/* Notification Detail Panel */}
                <SlidePanel
                    open={!!detailNotif}
                    onClose={() => setDetailNotif(null)}
                    title="Notification Detail"
                >
                    {detailNotif && (
                        <div className="space-y-4 [overflow-wrap:anywhere]">
                            <div>
                                <Label className="text-xs text-muted-foreground">ID</Label>
                                <p className="font-mono text-sm">{detailNotif.notification_id}</p>
                            </div>
                            <div>
                                <Label className="text-xs text-muted-foreground">Title</Label>
                                <p className="text-sm font-medium">{detailNotif.content?.title?.trim() || 'No title'}</p>
                            </div>
                            <div>
                                <Label className="text-xs text-muted-foreground">Body</Label>
                                <p className="text-sm text-foreground whitespace-pre-wrap">{detailNotif.content?.body || '-'}</p>
                            </div>
                            <div className="grid grid-cols-2 gap-3">
                                <div>
                                    <Label className="text-xs text-muted-foreground">Channel</Label>
                                    <p className="text-sm">{detailNotif.channel === 'in_app' ? 'In-App' : detailNotif.channel}</p>
                                </div>
                                <div>
                                    <Label className="text-xs text-muted-foreground">Priority</Label>
                                    <p className="text-sm">{detailNotif.priority}</p>
                                </div>
                                <div>
                                    <Label className="text-xs text-muted-foreground">Status</Label>
                                    <Badge variant="outline" className={`text-xs uppercase ${getStatusBadgeClass(detailNotif.status)}`}>
                                        {detailNotif.status}
                                    </Badge>
                                    {detailNotif.status === 'digested' && (
                                        <p className="text-xs text-muted-foreground mt-1">Batched into a digest and delivered via consolidated notification</p>
                                    )}
                                </div>
                                <div>
                                    <Label className="text-xs text-muted-foreground">Created At</Label>
                                    <p className="text-sm">{detailNotif.created_at ? new Date(detailNotif.created_at).toLocaleString() : '-'}</p>
                                </div>
                                {detailNotif.sent_at && (
                                    <div>
                                        <Label className="text-xs text-muted-foreground">Sent At</Label>
                                        <p className="text-sm">{new Date(detailNotif.sent_at).toLocaleString()}</p>
                                    </div>
                                )}
                                {detailNotif.delivered_at && (
                                    <div>
                                        <Label className="text-xs text-muted-foreground">Delivered At</Label>
                                        <p className="text-sm">{new Date(detailNotif.delivered_at).toLocaleString()}</p>
                                    </div>
                                )}
                                {detailNotif.read_at && (
                                    <div>
                                        <Label className="text-xs text-muted-foreground">Read At</Label>
                                        <p className="text-sm">{new Date(detailNotif.read_at).toLocaleString()}</p>
                                    </div>
                                )}
                                {detailNotif.failed_at && (
                                    <div>
                                        <Label className="text-xs text-muted-foreground">Failed At</Label>
                                        <p className="text-sm text-red-600">{new Date(detailNotif.failed_at).toLocaleString()}</p>
                                    </div>
                                )}
                                {(detailNotif.retry_count ?? 0) > 0 && (
                                    <div>
                                        <Label className="text-xs text-muted-foreground">Retry Count</Label>
                                        <p className="text-sm">{detailNotif.retry_count}</p>
                                    </div>
                                )}
                            </div>
                            {detailNotif.error_message && (
                                <div>
                                    <Label className="text-xs text-muted-foreground">Error</Label>
                                    <p className="text-sm text-red-600 bg-red-50 dark:bg-red-950/30 p-2 rounded font-mono">{detailNotif.error_message}</p>
                                </div>
                            )}
                            {(detailNotif.status === 'failed' || detailNotif.error_message || detailNotif.metadata?.failure_code) && <FailureContext metadata={detailNotif.metadata} />}
                            {detailNotif.status === 'snoozed' && detailNotif.snoozed_until && (
                                <div>
                                    <Label className="text-xs text-muted-foreground">Snoozed Until</Label>
                                    <p className="text-sm text-purple-700">{new Date(detailNotif.snoozed_until).toLocaleString()}</p>
                                </div>
                            )}
                            {detailNotif.user_id && (
                                <div>
                                    <Label className="text-xs text-muted-foreground">User</Label>
                                    <p className="text-sm">
                                        {users?.find(u => u.user_id === detailNotif.user_id)?.email || detailNotif.user_id}
                                    </p>
                                </div>
                            )}
                            {detailNotif.template_id && (
                                <div>
                                    <Label className="text-xs text-muted-foreground">Template</Label>
                                    <p className="text-sm font-mono">{detailNotif.template_id}</p>
                                </div>
                            )}
                            {detailNotif.content?.data && Object.keys(detailNotif.content.data).length > 0 && (
                                <div>
                                    <Label className="text-xs text-muted-foreground">Custom Data</Label>
                                    <pre className="text-xs bg-muted p-3 rounded-md whitespace-pre-wrap overflow-auto max-h-40 font-mono mt-1">
                                        {JSON.stringify(detailNotif.content.data, null, 2)}
                                    </pre>
                                </div>
                            )}
                            {canWrite && <div className="grid grid-cols-2 items-center gap-2 pt-2 border-t border-border sm:flex sm:flex-wrap [&>button]:h-auto [&>button]:min-h-11 [&>button]:whitespace-normal [&>button]:py-2">
                                {(detailNotif.status === 'pending' || detailNotif.status === 'queued') && (
                                    <Button variant="outline" size="sm" className="text-red-600 hover:text-red-700"
                                        onClick={() => handleCancel(detailNotif.notification_id)}
                                    >
                                        <XCircle className="h-3.5 w-3.5 mr-1.5" />Cancel
                                    </Button>
                                )}
                                {detailNotif.user_id && (detailNotif.status === 'sent' || detailNotif.status === 'delivered') && (
                                    <Button variant="outline" size="sm" className="min-h-11" disabled={bulkActing} onClick={handleDetailMarkRead}>
                                        <Eye className="h-3.5 w-3.5 mr-1.5" />Mark Read
                                    </Button>
                                )}
                                <NotificationSnoozeActions status={detailNotif.status}
                                    onSnooze={hours => handleSnooze(detailNotif.notification_id, hours)}
                                    onUnsnooze={() => handleUnsnooze(detailNotif.notification_id)} />
                                <Button variant="outline" size="sm" className="min-h-11"
                                    onClick={() => {
                                        notificationsAPI.bulkArchive(apiKey, { notification_ids: [detailNotif.notification_id], user_id: detailNotif.user_id })
                                            .then(() => { toast.success('Archived'); setDetailNotif(null); refresh(); })
                                            .catch(() => toast.error('Failed'));
                                    }}
                                >
                                    <Archive className="h-3.5 w-3.5 mr-1.5" />Archive
                                </Button>
                            </div>}
                        </div>
                    )}
                </SlidePanel>

                <EditablePreviewPanel
                    slidePreview={slidePreview}
                    audience={describePreviewAudience()}
                    templates={templates}
                    activePreviews={activePreviews}
                    savingDefaults={{}}
                    showDefaultActions={false}
                    onClose={() => {
                        setSlidePreview(null);
                        setPreviewSource(null);
                    }}
                    onRenderPreview={handleRenderPreview}
                    onSaveDefaults={() => { }}
                    onResetDefaults={() => { }}
                    onVariableEdit={updatePreviewVariable}
                />

                {/* Batch Send Dialog */}
                <Dialog open={canWrite && showBatchSend} onOpenChange={handleBatchOpenChange}>
                    <DialogContent className="max-w-3xl max-h-[94dvh] flex flex-col gap-3 [&>[data-slot=dialog-close]]:min-w-11 [&>[data-slot=dialog-close]]:min-h-11"
                        onOpenAutoFocus={handleBatchOpenAutoFocus} onCloseAutoFocus={handleBatchCloseAutoFocus}>
                        <DialogHeader>
                            <div className="flex flex-col items-start gap-2 pr-10 sm:flex-row sm:items-center sm:justify-between">
                                <div className="min-w-0">
                                    <DialogTitle>Send Batch Notifications</DialogTitle>
                                    <DialogDescription className="[@media(max-height:400px)]:sr-only">
                                        Upload a CSV file to personalize each notification.
                                    </DialogDescription>
                                </div>
                                <Button variant="outline" size="sm" onClick={downloadSampleCSV} className="min-h-11 shrink-0 text-xs">
                                    <Download className="h-3 w-3 mr-1.5" />
                                    Sample CSV
                                </Button>
                            </div>
                        </DialogHeader>

                        <div className="min-h-0 flex-1 overflow-y-auto py-2 space-y-4 pr-1">
                            {!batchCsvFile ? (
                                <div
                                    className={`relative rounded-xl border-2 border-dashed transition-colors duration-200 p-6 sm:p-10 [@media(max-height:480px)]:p-3 flex flex-col items-center justify-center text-center group cursor-pointer focus-within:border-primary focus-within:ring-2 focus-within:ring-ring/50 ${dragActive ? 'border-primary bg-primary/5' : 'border-muted-foreground/20 bg-muted/30 hover:bg-muted/50 hover:border-muted-foreground/40'}`}
                                    onDragOver={(e) => { e.preventDefault(); setDragActive(true); }}
                                    onDragLeave={(e) => { e.preventDefault(); setDragActive(false); }}
                                    onDrop={onDrop}
                                >
                                    <Input
                                        ref={batchInputRef}
                                        id="batch-file-input"
                                        type="file"
                                        aria-label="Choose CSV file"
                                        accept=".csv"
                                        onChange={(e) => {
                                            const file = e.target.files?.[0];
                                            if (file) handleFile(file);
                                        }}
                                        className="absolute inset-0 z-10 h-full w-full cursor-pointer opacity-0"
                                    />
                                    <div className="w-16 h-16 rounded-full bg-background border border-border flex items-center justify-center mb-4 [@media(max-height:480px)]:hidden motion-safe:group-hover:scale-110 motion-safe:transition-transform duration-200">
                                        <UploadCloud className={`h-8 w-8 ${dragActive ? 'text-primary' : 'text-muted-foreground'}`} />
                                    </div>
                                    <div className="space-y-1">
                                        <p className="text-sm font-medium">Click to upload or drag and drop</p>
                                        <p className="text-xs text-muted-foreground">Standard CSV files only</p>
                                    </div>
                                </div>
                            ) : (
                                <div className="space-y-4">
                                    <div className="flex items-center justify-between bg-muted/40 p-3 rounded-lg border border-border">
                                        <div className="flex min-w-0 flex-1 items-center gap-3">
                                            <div className="p-2 bg-background rounded border border-border">
                                                <FileText className="h-5 w-5 text-primary" />
                                            </div>
                                            <div className="min-w-0">
                                                <p className="text-sm font-medium truncate" title={batchCsvFile.name}>{batchCsvFile.name}</p>
                                                <p className="text-xs text-muted-foreground">{(batchCsvFile.size / 1024).toFixed(1)} KB • {batchRows.length} {batchRows.length === 1 ? 'row' : 'rows'} detected</p>
                                            </div>
                                        </div>
                                        <Button variant="ghost" size="sm" aria-label="Remove CSV file" autoFocus onClick={() => {
                                            restoreBatchInput.current = true;
                                            setBatchCsv(null);
                                        }} className="min-h-11 min-w-11 shrink-0 p-0">
                                            <X className="h-4 w-4" />
                                        </Button>
                                    </div>

                                    {batchRows.length > 0 && (
                                        <div className="space-y-2">
                                            <div className="flex items-center justify-between">
                                                <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">Data Preview (First 5 rows)</h4>
                                                <Badge variant="outline" className="text-[10px] font-normal">
                                                    Showing {Math.min(5, batchRows.length)} of {batchRows.length}
                                                </Badge>
                                            </div>
                                            <div className="rounded-lg border border-border overflow-hidden">
                                                <Table>
                                                    <TableHeader className="bg-muted/50">
                                                        <TableRow className="hover:bg-transparent">
                                                            {Object.keys(batchRows[0]).slice(0, 4).map(k => (
                                                                <TableHead key={k} className="h-9 px-3 text-[11px] font-bold">{k}</TableHead>
                                                            ))}
                                                            {Object.keys(batchRows[0]).length > 4 && <TableHead className="h-9 px-3 text-[11px] font-bold">...</TableHead>}
                                                        </TableRow>
                                                    </TableHeader>
                                                    <TableBody>
                                                        {batchRows.slice(0, 5).map((row, i) => (
                                                            <TableRow key={i} className="hover:bg-transparent border-b last:border-0">
                                                                {Object.keys(row).slice(0, 4).map(k => (
                                                                    <TableCell key={k} className="py-2 px-3 text-xs max-w-[120px] truncate">{String(row[k] || '-')}</TableCell>
                                                                ))}
                                                                {Object.keys(row).length > 4 && <TableCell className="py-2 px-3 text-xs">...</TableCell>}
                                                            </TableRow>
                                                        ))}
                                                    </TableBody>
                                                </Table>
                                            </div>
                                        </div>
                                    )}

                                    {!batchRows[0]?.user_id && batchRows.length > 0 && (
                                        <div className="flex items-start gap-2 p-3 bg-red-50 border border-red-100 rounded-lg dark:bg-red-950/20 dark:border-red-900/30">
                                            <AlertCircle className="h-4 w-4 text-red-600 mt-0.5 shrink-0" />
                                            <p className="text-xs text-red-700 dark:text-red-400">
                                                Column <code className="bg-red-100 dark:bg-red-900/40 px-1 rounded">user_id</code> is missing or empty. Please check your CSV.
                                            </p>
                                        </div>
                                    )}
                                </div>
                            )}

                            <div className="bg-muted/30 p-4 rounded-xl text-[11px] space-y-2 border border-border">
                                <p className="font-semibold text-foreground/80 flex items-center gap-1.5">
                                    <FileText className="h-3 w-3" />
                                    CSV Format Guide
                                </p>
                                <div className="grid grid-cols-1 sm:grid-cols-2 gap-x-4 gap-y-2 text-muted-foreground">
                                    <p><span className="text-foreground">Required:</span> user_id, channel</p>
                                    <p><span className="text-foreground">Content:</span> template_id OR (title & body)</p>
                                    <p><span className="text-foreground">Optional:</span> priority, scheduled_at</p>
                                    <p><span className="text-foreground">Variables:</span> Any other columns</p>
                                </div>
                            </div>
                        </div>

                        <div className="flex flex-wrap justify-end gap-2 pt-3 border-t border-border bg-background mt-auto">
                            <Button variant="outline" className="min-h-11" onClick={() => handleBatchOpenChange(false)}>Cancel</Button>
                            <Button
                                onClick={handleBatchSend}
                                disabled={batchSending || !batchRows[0]?.user_id}
                                className="min-h-11 min-w-[120px]"
                            >
                                {batchSending ? 'Processing...' : (
                                    <>
                                        <Send className="h-3.5 w-3.5 mr-2" />
                                        Send {batchRows.length === 1 ? '1 Notification' : batchRows.length > 1 ? `${batchRows.length} Notifications` : 'Batch'}
                                    </>
                                )}
                            </Button>
                        </div>
                    </DialogContent>
                </Dialog>
            </CardContent >
        </Card >
    );
};

export default AppNotifications;

const WebhookTargetSelect: React.FC<{
    targets: string[];
    value: string[];
    onChange: (value: string[]) => void;
}> = ({ targets, value, onChange }) => {
    // const toggleTarget = (name: string) => {
    //     if (value.includes(name)) {
    //         onChange(value.filter(t => t !== name));
    //         return;
    //     }
    //     onChange([...value, name]);
    // };

    return (
        <div className="space-y-2">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
                <span>Selected {value.length} of {targets.length}</span>
                <div className="flex gap-2">
                    <button type="button" className="min-h-11 px-2 hover:text-foreground underline-offset-2 hover:underline" onClick={() => onChange(targets)}>Select all</button>
                    <button type="button" className="min-h-11 px-2 hover:text-foreground underline-offset-2 hover:underline" onClick={() => onChange([])}>Clear</button>
                </div>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-2 p-3 border border-border rounded-lg bg-card/30">
                {targets.map(name => (
                    <div key={name} className="flex items-center gap-2 rounded-md border border-border/70 bg-background px-2.5 py-2">
                        <Checkbox
                            id={`webhook-${name}`}
                            checked={value.includes(name)}
                            onCheckedChange={(checked) => {
                                if (checked) {
                                    onChange([...value, name]);
                                } else {
                                    onChange(value.filter(t => t !== name));
                                }
                            }}
                        />
                        <Label htmlFor={`webhook-${name}`} className="text-sm cursor-pointer break-all">{name}</Label>
                    </div>
                ))}
            </div>
        </div>
    );
};
