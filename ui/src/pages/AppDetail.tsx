import { automationTriggerClass, automationMenuClass } from '../lib/automation-select';
import { loadWorkflowCatalog } from '../lib/workflowCatalog';
import { localWorkflows } from '../lib/dashboardScope';
import { channelSettingsPatch } from "../lib/channelSettingsPatch";
import React, { lazy, Suspense, useEffect, useState, useCallback, useRef } from 'react';
import { Navigate, useParams, useNavigate, useSearchParams } from 'react-router-dom';
import { applicationsAPI } from '../services/api';
import { useAppProviders } from '../hooks/use-app-providers';
import type { Application, ApplicationSettings, Workflow as WorkflowType } from '../types';

import { Button } from '../components/ui/button';
import { StreamOrigins } from '../components/apps/StreamOrigins';
import { Card, CardHeader, CardTitle, CardContent } from '../components/ui/card';
import { Input } from '../components/ui/input';
import { Label } from '../components/ui/label';
import { Textarea } from '../components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select';
import { Spinner } from '../components/ui/spinner';
import { Checkbox } from '../components/ui/checkbox';
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '../components/ui/accordion';
import { toast } from 'sonner';
import { Copy, Check, Zap, Mail, Route, Timer } from 'lucide-react';
import { useApiQuery } from '../hooks/use-api-query';
import ConfirmDeleteDialog from '../components/ConfirmDeleteDialog';
import { accountBillingHref, VALID_TABS, type TabId } from '../config/appDetailNav';
import { useAppNav } from '../contexts/AppNavContext';
import { useAuth } from '../contexts/AuthContext';

const AppUsers = lazy(() => import('../components/AppUsers'));
const AppTemplates = lazy(() => import('../components/AppTemplates'));
const AppNotifications = lazy(() => import('../components/AppNotifications'));
const AppFiles = lazy(() => import('../components/AppFiles'));
const AppTeam = lazy(() => import('../components/apps/AppTeam'));
const AppProviders = lazy(() => import('../components/apps/AppProviders'));
const AppEnvironments = lazy(() => import('../components/apps/AppEnvironments'));
const AppImport = lazy(() => import('../components/apps/AppImport'));
const AppCodeSamples = lazy(() => import('../components/apps/AppCodeSamples'));
const DigestRulesList = lazy(() => import('./digest/DigestRulesList'));
const TopicsList = lazy(() => import('./topics/TopicsList'));
const SchedulesList = lazy(() => import('./schedules/SchedulesList'));
const WorkflowsList = lazy(() => import('./workflows/WorkflowsList'));
const TemplateLibrary = lazy(() => import('./TemplateLibrary'));
const SMSConnection = lazy(() => import('../components/whatsapp/ChannelConnections').then(module => ({ default: module.Connection })));
const AppBizBilling = lazy(() => import('../components/AppBizBilling'));

const AppDetailContent: React.FC<{ currentUserId?: string }> = ({ currentUserId }) => {
    const { id } = useParams<{ id: string }>();
    const navigate = useNavigate();
    const [searchParams, setSearchParams] = useSearchParams();
    const { setAppId: setNavAppId, setAppName: setNavAppName, setUnreadCount: setNavUnreadCount } = useAppNav();
    const [app, setApp] = useState<Application | null>(null);
    const isOwner = app?.role === 'owner'
        || (!app?.role && !!currentUserId && app?.admin_user_id === currentUserId);
    const canManageApp = isOwner || app?.role === 'admin';
    const canWriteMessaging = canManageApp || app?.role === 'editor';
    const [loading, setLoading] = useState(true);
    const alive = useRef(true);
    useEffect(() => { alive.current = true; return () => { alive.current = false; }; }, []);
	const refreshOwnerPhoneStatus = useCallback(async () => {
		if (!id) return;
		const latest = await applicationsAPI.get(id);
		if (!alive.current) return;
		setApp(current => current?.app_id === latest.app_id ? { ...current, owner_phone_verified: latest.owner_phone_verified } : current);
		if (latest.owner_phone_verified !== true) throw new Error('Owner verification status unavailable');
	}, [id]);

    const tabParam = searchParams.get('tab') as TabId | null;
    const messagingEnvironment=searchParams.get('environment')||'default';
	const setMessagingEnvironment = (environmentId: string) => {
		setSearchParams(previous => {
			const next = new URLSearchParams(previous);
			if (environmentId === 'default') next.delete('environment');
			else next.set('environment', environmentId);
			return next;
		});
	};
	const messagingScope=`${id}:${messagingEnvironment}`;
    const messagingApiKey=messagingEnvironment==='default' ? app?.api_key||'' : `dashboard:${id}:${messagingEnvironment}`;
    const activeTab: TabId = tabParam && VALID_TABS.includes(tabParam) ? tabParam : 'overview';

    // Local state for editing
    const [appName, setAppName] = useState('');
    const [description, setDescription] = useState('');
    const [overviewSaving, setOverviewSaving] = useState(false);
    const overviewSaveInFlight = useRef(false);
    const [webhookUrl, setWebhookUrl] = useState('');
    const [settings, setSettings] = useState<ApplicationSettings>({});
    const { webhooks, loading: providersLoading, error: providersError, refetch: refreshProviders } = useAppProviders(id);
    const overviewDirty = !!app && (appName !== app.app_name || description !== (app.description || ''));
    const overviewDirtyRef = useRef(overviewDirty);
    overviewDirtyRef.current = overviewDirty;

    useEffect(() => {
        if (!overviewDirty) return;
        const unload = (event: BeforeUnloadEvent) => { event.preventDefault(); event.returnValue = ''; };
        const navigate = (event: Event) => {
            if ((event as CustomEvent<{ nextPath: string }>).detail?.nextPath !== `/apps/${id}`) event.preventDefault();
        };
        window.addEventListener('beforeunload', unload);
        window.addEventListener('application:before-navigate', navigate);
        return () => {
            window.removeEventListener('beforeunload', unload);
            window.removeEventListener('application:before-navigate', navigate);
        };
    }, [overviewDirty, id]);

    const [staticHeadersText, setStaticHeadersText] = useState('');
    const [eventMappingText, setEventMappingText] = useState('');
    const [showApiKey, setShowApiKey] = useState(false);
    const [revealedApiKey, setRevealedApiKey] = useState("");
    const [copied, setCopied] = useState(false);
    const [, setUnreadCountLocal] = useState(0);
    const [confirmAction, setConfirmAction] = useState<'regenerate-key' | 'delete-app' | null>(null);
    const [confirmLoading, setConfirmLoading] = useState(false);

    const revealRequest = useRef(0);
    useEffect(() => {
        if (activeTab !== 'integration' || !isOwner) {
            setShowApiKey(false);
            setRevealedApiKey('');
            setConfirmAction(null);
        }
        return () => { revealRequest.current++; };
    }, [activeTab, isOwner]);

    const { data: workflowsData } = useApiQuery(
        () => loadWorkflowCatalog(app!.api_key),
        [app?.api_key, activeTab, canManageApp],
        {
            enabled: canManageApp && !!app?.api_key && activeTab === 'settings',
            cacheKey: `app-workflows-settings-${app?.app_id}`
        }
    );
    const workflows: WorkflowType[] = localWorkflows(workflowsData?.workflows, app?.api_key, app?.app_id);
    const savedHook = settings.on_user_created_trigger_id;
    const canEditInbound = workflows.length > 0 || !!app?.settings?.inbound_webhook_config;


    useEffect(() => {
        setRevealedApiKey("");
        setNavAppId(id ?? null);
        return () => {
            setNavAppId(null);
            setNavAppName('');
            setNavUnreadCount(0);
        };
    }, [id, setNavAppId, setNavAppName, setNavUnreadCount]);

    const handleUnreadCount = useCallback((count: number) => {
        if (!alive.current) return;
        setUnreadCountLocal(count);
        setNavUnreadCount(count);
    }, [setNavUnreadCount]);

    const [entryFailed, setEntryFailed] = useState(false);
    const [entryAttempt, setEntryAttempt] = useState(0);
    useEffect(() => {
        if (!id) return;
        let ignore = false;
        const doFetch = async () => {
            setLoading(true);
            setEntryFailed(false);
            try {
                const appData = await applicationsAPI.get(id);
                if (ignore || appData.app_id !== id) return;
                setApp(appData);
                setAppName(appData.app_name);
                setNavAppName(appData.app_name);
                setDescription(appData.description || '');
                setWebhookUrl(appData.webhook_url || '');
                setSettings(appData.settings || {});
                localStorage.setItem('last_api_key', appData.api_key);
                localStorage.setItem('last_app_id', appData.app_id);
                localStorage.setItem('last_app_name', appData.app_name);
                window.dispatchEvent(new CustomEvent('app-name-updated', { detail: appData.app_name }));
                const text = Object.entries(appData.settings?.validation_config?.static_headers || {})
                    .map(([k, v]) => `${k}: ${v}`).join('\n');
                setStaticHeadersText(text);
                setEventMappingText(JSON.stringify(appData.settings?.inbound_webhook_config?.event_mapping || {}, null, 2));

            } catch (error) {
                if (ignore) return;
                // Denied and absent apps must remain indistinguishable.
                const status = (error as { response?: { status?: number } } | null)?.response?.status;
                setEntryFailed(status !== 401 && status !== 403 && status !== 404);
            } finally {
                if (!ignore) setLoading(false);
            }
        };
        doFetch();
        return () => { ignore = true; };
    }, [id, entryAttempt]);


    const fetchAppDetails = async () => {
        if (!alive.current || !id) return;
        setLoading(true);
        try {
            const appData = await applicationsAPI.get(id);
            if (!alive.current || appData.app_id !== id) return;
            setApp(appData);
            if (!overviewDirtyRef.current) {
                setAppName(appData.app_name);
                setDescription(appData.description || '');
            }
            setNavAppName(appData.app_name);
            setWebhookUrl(appData.webhook_url || '');
            setSettings(appData.settings || {});
            // Fetch webhook endpoints from providers
            void refreshProviders();

            // Persist for standalone pages
            localStorage.setItem('last_api_key', appData.api_key);
            localStorage.setItem('last_app_id', appData.app_id);
            localStorage.setItem('last_app_name', appData.app_name);
            window.dispatchEvent(new CustomEvent('app-name-updated', { detail: appData.app_name }));

            // Initialize static headers text
            const text = Object.entries(appData.settings?.validation_config?.static_headers || {})
                .map(([k, v]) => `${k}: ${v}`).join('\n');
            setStaticHeadersText(text);
            setEventMappingText(JSON.stringify(appData.settings?.inbound_webhook_config?.event_mapping || {}, null, 2));
        } catch (error) {
            console.error('Failed to fetch app details:', error);
        } finally {
            if (alive.current) setLoading(false);
        }
    };

    const handleUpdateOverview = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!id || !canManageApp || overviewSaveInFlight.current) return;
        overviewSaveInFlight.current = true;
        setOverviewSaving(true);
        try {
            const updated = await applicationsAPI.update(id, {
                app_name: appName,
                description: description,
                webhook_url: webhookUrl,
            });
            if (!alive.current) return;
            setApp(updated);
            setSettings(updated.settings || {});
            setStaticHeadersText(Object.entries(updated.settings?.validation_config?.static_headers || {}).map(([key,value]) => `${key}: ${value}`).join('\n'));
            setEventMappingText(JSON.stringify(updated.settings?.inbound_webhook_config?.event_mapping || {}, null, 2));
            localStorage.setItem('last_app_name', updated.app_name);
            setNavAppName(updated.app_name);
            window.dispatchEvent(new CustomEvent('app-name-updated', { detail: updated.app_name }));
            toast.success('Application updated successfully!');
        } catch (error) {
            console.error('Failed to update application:', error);
            toast.error('Failed to update application');
        } finally {
            overviewSaveInFlight.current = false;
            if (alive.current) setOverviewSaving(false);
        }
    };

    const handleRegenerateKey = async () => {
        if (!id || !isOwner) return;
        setConfirmLoading(true);
        try {
            await applicationsAPI.regenerateKey(id);
            revealRequest.current++;
            setRevealedApiKey(""); setShowApiKey(false);
            fetchAppDetails();
            toast.success('API Key regenerated successfully!');
            setConfirmAction(null);
        } catch (error) {
            console.error('Failed to regenerate key:', error);
            toast.error('Failed to regenerate API key');
        } finally {
            setConfirmLoading(false);
        }
    };

    const handleDeleteApp = async () => {
        if (!id || !isOwner) return;
        setConfirmLoading(true);
        try {
            await applicationsAPI.delete(id);
            setConfirmAction(null);
            toast.success('Application deleted successfully');
            navigate('/');
        } catch (error) {
            console.error('Failed to delete application:', error);
            toast.error('Failed to delete application');
        } finally {
            setConfirmLoading(false);
        }
    };

    useEffect(() => {
        if (activeTab === 'notifications') {
            void refreshProviders();
        }
    }, [activeTab, id]);

    if (loading || (app && app.app_id !== id)) return <div className="flex justify-center items-center min-h-screen"><Spinner /></div>;
    if (!app && entryFailed) return (
        <div className="mx-auto max-w-md space-y-4 px-4 py-12 text-center">
            <p role="alert">Could not load this application. Please try again.</p>
            <Button type="button" className="min-h-11" onClick={() => setEntryAttempt(attempt => attempt + 1)}>
                Retry application
            </Button>
        </div>
    );
    if (!app) return <div className="flex justify-center items-center min-h-screen">Application not found</div>;

    return (
        <div className="mx-auto max-w-7xl">
            <Suspense fallback={<div role="status" className="p-6 text-sm text-muted-foreground">Loading section...</div>}>
            <div className="space-y-6">
                {activeTab === 'overview' && (
                    <>
                        <Card>
                            <CardHeader className='flex items-center justify-between'>
                                <CardTitle>Application Details</CardTitle>
                                <div className="mt-2 flex flex-wrap items-center gap-2 text-xs text-muted-foreground sm:text-sm">
                                    <span className="font-medium">ID</span>
                                    <code className="rounded-md border border-border/80 bg-background/80 px-2 py-0.5 font-mono text-[11px] font-semibold sm:text-xs break-all">
                                        {app.app_id}
                                    </code>
                                    <Button variant="outline" size="sm" className="min-h-11 min-w-11" aria-label="Copy application ID" title="Copy application ID" onClick={() => {
                                        navigator.clipboard.writeText(app.app_id);
                                        setCopied(true);
                                        setTimeout(() => setCopied(false), 2000);
                                    }}>
                                        {copied ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                                    </Button>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <form onSubmit={handleUpdateOverview} aria-busy={overviewSaving} className="space-y-4">
                                    <div className="space-y-2">
                                        <Label htmlFor="appName">Application Name</Label>
                                        <Input
                                            id="appName"
                                            className="max-lg:min-h-11"
                                            type="text"
                                            value={appName}
                                            disabled={overviewSaving}
                                            readOnly={!canManageApp}
                                            onChange={(e) => setAppName(e.target.value)}
                                            required
                                        />
                                    </div>
                                    <div className="space-y-2">
                                        <Label htmlFor="description">Description</Label>
                                        <Textarea
                                            id="description"
                                            className="min-h-25"
                                            value={description}
                                            disabled={overviewSaving}
                                            readOnly={!canManageApp}
                                            onChange={(e) => setDescription(e.target.value)}
                                        />
                                    </div>

                                    {canManageApp && <div className="flex items-center justify-end gap-3">
                                        {overviewDirty && <p role="status" className="text-xs text-muted-foreground">Unsaved changes</p>}
                                        <Button type="submit" disabled={overviewSaving} className="w-24 max-lg:min-h-11">{overviewSaving ? 'Saving...' : 'Save'}</Button>
                                    </div>}
                                </form>
                            </CardContent>
                        </Card>
                        <Suspense fallback={<div role="status" className="p-6 text-sm text-muted-foreground">Loading integration samples...</div>}>
                            <AppCodeSamples appId={app.app_id} apiKey={app.api_key} />
                        </Suspense>
                    </>
                )}

                {app && activeTab === 'users' && (
                    <AppUsers key={messagingScope} apiKey={messagingApiKey} appId={app.app_id} canWrite={canWriteMessaging} />
                )}
                {app && activeTab === 'templates' && (
                    <AppTemplates key={messagingScope} appId={app.app_id} apiKey={messagingApiKey} environmentId={messagingEnvironment} webhooks={webhooks} canWrite={canWriteMessaging} />
                )}
                {app && activeTab === 'browse-library' && (
                    <TemplateLibrary key={messagingScope} />
                )}
                {app && activeTab === 'notifications' && (
                    <AppNotifications key={messagingScope} apiKey={messagingApiKey} appId={app.app_id} providersLoading={providersLoading} providersError={providersError} webhooks={webhooks} onUnreadCount={handleUnreadCount} ownerPhoneVerified={app.owner_phone_verified} ownerUserId={app.admin_user_id} onOwnerPhoneVerified={refreshOwnerPhoneStatus} canWrite={canWriteMessaging} />
                )}

                {activeTab === 'files' && (
                    <AppFiles key={messagingScope} apiKey={messagingApiKey} canWrite={canWriteMessaging} />
                )}

                {app && activeTab === 'whatsapp' && (
                    <Card><CardHeader><CardTitle role="heading" aria-level={2}>WhatsApp (Upcoming)</CardTitle></CardHeader><CardContent><p className="text-sm text-muted-foreground">The WhatsApp interface is planned for a future release. Historical messages remain available in Notifications.</p></CardContent></Card>
                )}

                {!canManageApp && (activeTab === 'settings' || activeTab === 'import') && (
                    <Card>
                        <CardHeader><CardTitle>{activeTab === 'settings' ? 'Configuration' : 'Import'}</CardTitle></CardHeader>
                        <CardContent>
                            <p className="text-sm text-muted-foreground">
                                {activeTab === 'settings'
                                    ? 'Ask the application owner or admin to change settings.'
                                    : 'Ask an owner or admin of both applications to link resources.'}
                            </p>
                        </CardContent>
                    </Card>
                )}
                {activeTab === 'settings' && canManageApp && (
                    <Card>
                        <CardHeader>
                            <CardTitle>Configuration</CardTitle>
                            <p className="text-muted-foreground text-sm">
                                Manage configuration for this application.
                            </p>
                        </CardHeader>
                        <CardContent className="space-y-4">
                            <form
                                onSubmit={async (e) => {
                                    e.preventDefault();
                                    try {
                                        // Validate event mapping JSON before save (if Inbound Webhooks section exists)
                                        if (canEditInbound && eventMappingText.trim()) {
                                            try {
                                                const parsed = JSON.parse(eventMappingText);
                                                if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
                                                    toast.error('Event mapping must be a JSON object');
                                                    return;
                                                }
                                                if (Object.entries(parsed).some(([event, trigger]) =>
                                                    !event.trim() || typeof trigger !== 'string' || !trigger.trim()
                                                )) {
                                                    toast.error('Give each event a name and a workflow trigger ID. Remove the event to stop it.');
                                                    return;
                                                }
                                            } catch {
                                                toast.error('Event mapping must be valid JSON');
                                                return;
                                            }
                                        }
                                        await applicationsAPI.updateSettings(id!, { ...channelSettingsPatch(app.settings || {}, settings), settings_revision: app.updated_at });
                                        await fetchAppDetails();
                                        toast.success('Settings saved successfully!');
                                    } catch (err: any) {
                                        toast.error('Error saving settings: ' + (err.response?.data?.error?.message || err.response?.data?.message || err.message));
                                    }
                                }}
                                className="space-y-4 max-lg:[&_[data-slot=input]]:min-h-11 max-lg:[&_[data-slot=select-trigger]]:min-h-11 max-lg:[&_[data-slot=button]]:min-h-11 max-lg:[&_[data-slot=checkbox]]:after:-inset-[15px]"
                            >
                                <Accordion type="multiple" defaultValue={["core-settings", "auth-security", "email-channel"]} className="w-full space-y-4">
                                    <AccordionItem value="core-settings" className="border bg-card rounded-lg px-4">
                                        <AccordionTrigger className="text-base font-semibold hover:no-underline">Core Settings</AccordionTrigger>
                                        <AccordionContent className="pt-4 pb-4">
                                            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                                                <div className="space-y-2">
                                                    <Label htmlFor="rateLimit">Rate Limit (requests/hour)</Label>
                                                    <Input
                                                        id="rateLimit"
                                                        type="number"
                                                        value={settings.rate_limit || 0}
                                                        onChange={(e) => setSettings({ ...settings, rate_limit: parseInt(e.target.value) || 0 })}
                                                        placeholder="e.g. 1000"
                                                    />
                                                    <p className="text-sm text-muted-foreground">
                                                        {app.rate_limit_enforced === true
                                                            ? 'Application quota enforcement is enabled. All API keys and environments share this hourly limit. A broadcast counts as one request.'
                                                            : app.rate_limit_enforced === false
                                                                ? 'Application quota enforcement is disabled on this deployment. This value is saved but does not restrict requests yet.'
                                                                : 'Application quota enforcement status is unavailable. Reload after the server is updated.'}
                                                    </p>
                                                </div>

                                                <div className="space-y-2">
                                                    <Label htmlFor="retryAttempts">Retry Attempts</Label>
                                                    <Input
                                                        id="retryAttempts"
                                                        type="number"
                                                        value={settings.retry_attempts || 0}
                                                        onChange={(e) => setSettings({ ...settings, retry_attempts: parseInt(e.target.value) || 0 })}
                                                        placeholder="e.g. 3"
                                                    />
                                                </div>

                                                <div className="space-y-2">
                                                    <Label htmlFor="defaultTemplate">Default Template ID</Label>
                                                    <Input
                                                        id="defaultTemplate"
                                                        type="text"
                                                        value={settings.default_template || ''}
                                                        onChange={(e) => setSettings({ ...settings, default_template: e.target.value })}
                                                        placeholder="Template UUID"
                                                    />
                                                </div>

                                                <div className="flex flex-col justify-end space-y-4">
                                                    <div className="flex items-center space-x-3">
                                                        <Checkbox
                                                            id="enableWebhooks"
                                                            checked={!!settings.enable_webhooks}
                                                            onCheckedChange={(checked) => setSettings({ ...settings, enable_webhooks: !!checked })}
                                                        />
                                                        <Label htmlFor="enableWebhooks" className="font-medium cursor-pointer max-lg:min-h-11">
                                                            Enable Webhooks
                                                        </Label>
                                                    </div>
                                                    <div className="flex items-center space-x-3">
                                                        <Checkbox
                                                            id="enableAnalytics"
                                                            checked={!!settings.enable_analytics}
                                                            onCheckedChange={(checked) => setSettings({ ...settings, enable_analytics: !!checked })}
                                                        />
                                                        <Label htmlFor="enableAnalytics" className="font-medium cursor-pointer max-lg:min-h-11">
                                                            Enable Analytics
                                                        </Label>
                                                    </div>
                                                </div>
                                            </div>
                                        </AccordionContent>
                                    </AccordionItem>

                                    {(workflows.length > 0 || savedHook) && (
                                        <AccordionItem value="workflow-hooks" className="border bg-card rounded-lg px-4">
                                            <AccordionTrigger className="text-base font-semibold hover:no-underline">Workflow Hooks</AccordionTrigger>
                                            <AccordionContent className="pt-4 pb-4">
                                                <div className="space-y-2">
                                                    <Label htmlFor="onUserCreated">On User Created Workflow</Label>
                                                    <Select
                                                        value={settings.on_user_created_trigger_id || 'none'}
                                                        onValueChange={(val) => setSettings({ ...settings, on_user_created_trigger_id: val === 'none' ? '' : val })}
                                                    >
                                                        <SelectTrigger id="onUserCreated" className={automationTriggerClass}>
                                                            <SelectValue placeholder="None" />
                                                        </SelectTrigger>
                                                        <SelectContent position="popper" align="start" collisionPadding={12} className={automationMenuClass}>
                                                            <SelectItem value="none">None</SelectItem>
                                                            {savedHook && savedHook !== 'none' && !workflows.some(w => w.trigger_id === savedHook) && (
                                                                <SelectItem value={savedHook} disabled>Unavailable ({savedHook})</SelectItem>
                                                            )}
                                                            {workflows.map((w) => (
                                                                <SelectItem key={w.id} value={w.trigger_id}>{w.name} ({w.trigger_id})</SelectItem>
                                                            ))}
                                                        </SelectContent>
                                                    </Select>
                                                    <p className="text-xs text-muted-foreground">Trigger this workflow when a new user is created (via API or dashboard)</p>
                                                </div>
                                            </AccordionContent>
                                        </AccordionItem>
                                    )}

                                    {canEditInbound && (
                                        <AccordionItem value="inbound-webhooks" className="border bg-card rounded-lg px-4">
                                            <AccordionTrigger className="text-base font-semibold hover:no-underline">Inbound Webhooks</AccordionTrigger>
                                            <AccordionContent className="pt-4 pb-4">
                                                <p className="text-sm text-muted-foreground mb-4">
                                                    Receive webhooks from external systems (Stripe, CRM, etc.) and trigger workflows. Use X-API-Key to identify the app.
                                                </p>
                                                <div className="space-y-4">
                                                    <div className="space-y-2">
                                                        <Label htmlFor="inboundWebhookSecret">Webhook Secret (optional)</Label>
                                                        <Input
                                                            id="inboundWebhookSecret"
                                                            type="password"
                                                            value={settings.inbound_webhook_config?.secret || ''}
                                                            onChange={(e) => setSettings({
                                                                ...settings,
                                                                inbound_webhook_config: {
                                                                    ...settings.inbound_webhook_config,
                                                                    secret: e.target.value
                                                                }
                                                            })}
                                                            placeholder="Leave empty to skip HMAC verification"
                                                        />
                                                        <p className="text-xs text-muted-foreground">If set, send X-Webhook-Signature: sha256=&lt;hex&gt; (HMAC-SHA256 of body)</p>
                                                    </div>
                                                    <div className="space-y-2">
                                                        <Label htmlFor="inboundEventMapping">Event Mapping (JSON)</Label>
                                                        <Textarea
                                                            id="inboundEventMapping"
                                                            className="font-mono text-sm"
                                                            rows={4}
                                                            value={eventMappingText}
                                                            onChange={(e) => {
                                                                const raw = e.target.value;
                                                                setEventMappingText(raw);
                                                                try {
                                                                    const parsed = JSON.parse(raw.trim() || '{}');
                                                                    if (typeof parsed === 'object' && parsed !== null && !Array.isArray(parsed)) {
                                                                        setSettings({
                                                                            ...settings,
                                                                            inbound_webhook_config: {
                                                                                ...settings.inbound_webhook_config,
                                                                                event_mapping: parsed
                                                                            }
                                                                        });
                                                                    }
                                                                } catch { /* allow typing */ }
                                                            }}
                                                            placeholder='{"payment.received": "payment_workflow", "order.shipped": "shipping_workflow"}'
                                                        />
                                                        <p className="text-xs text-muted-foreground">Match each event name to a workflow trigger ID. Remove an event and save to stop that trigger. POST body: {"{ \"event\": \"...\", \"user_id\": \"external_id or email\", \"payload\": {...} }"}</p>
                                                    </div>
                                                    <div className="p-3 bg-muted rounded text-xs font-mono">
                                                        POST /v1/webhooks/inbound<br />
                                                        Headers: X-API-Key (required), X-Webhook-Signature (if secret set)
                                                    </div>
                                                </div>
                                            </AccordionContent>
                                        </AccordionItem>
                                    )}

                                    <AccordionItem value="auth-security" className="border bg-card rounded-lg px-4">
                                        <AccordionTrigger className="text-base font-semibold hover:no-underline">Authentication & Security</AccordionTrigger>
                                        <AccordionContent className="pt-4 pb-4">
                                            <div className="space-y-4">
                                                <StreamOrigins
                                                    origins={settings.stream_origins}
                                                    saved={app.settings?.stream_origins}
                                                    onChange={origins => setSettings({ ...settings, stream_origins: origins })}
                                                />
                                                <StreamOrigins
                                                    kind="api"
                                                    origins={settings.api_origins}
                                                    saved={app.settings?.api_origins}
                                                    onChange={origins => setSettings({ ...settings, api_origins: origins })}
                                                />
                                                <div className="space-y-2">
                                                    <Label htmlFor="validationUrl">Validation URL (Zero-Trust API)</Label>
                                                    <Input
                                                        id="validationUrl"
                                                        type="url"
                                                        value={settings.validation_url || ''}
                                                        onChange={(e) => setSettings({ ...settings, validation_url: e.target.value })}
                                                        placeholder="https://your-bank.com/api/verify-token"
                                                    />
                                                    <p className="text-xs text-muted-foreground">
                                                        If set, FreeRangeNotify will call this URL to verify user tokens before allowing SSE connections.
                                                    </p>
                                                </div>

                                                {settings.validation_url && (
                                                    <div className="p-4 border border-border rounded bg-muted space-y-4">
                                                        <h5 className="font-semibold text-sm text-foreground">Validation Request Configuration</h5>

                                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                                            <div className="space-y-2">
                                                                <Label htmlFor="validationMethod" className="text-xs">Method</Label>
                                                                <Select
                                                                    value={settings.validation_config?.method || 'POST'}
                                                                    onValueChange={(value) => setSettings({
                                                                        ...settings,
                                                                        validation_config: {
                                                                            ...settings.validation_config,
                                                                            method: value,
                                                                            token_placement: settings.validation_config?.token_placement || 'body_json',
                                                                            token_key: settings.validation_config?.token_key || 'token',
                                                                        }
                                                                    })}
                                                                >
                                                                    <SelectTrigger id="validationMethod" className={automationTriggerClass}>
                                                                        <SelectValue />
                                                                    </SelectTrigger>
                                                                    <SelectContent position="popper" align="start" collisionPadding={12} className={automationMenuClass}>
                                                                        <SelectItem value="POST">POST</SelectItem>
                                                                        <SelectItem value="GET">GET</SelectItem>
                                                                    </SelectContent>
                                                                </Select>
                                                            </div>
                                                            <div className="space-y-2">
                                                                <Label htmlFor="tokenPlacement" className="text-xs">Token Placement</Label>
                                                                <Select
                                                                    value={settings.validation_config?.token_placement || 'body_json'}
                                                                    onValueChange={(value) => setSettings({
                                                                        ...settings,
                                                                        validation_config: {
                                                                            ...settings.validation_config,
                                                                            method: settings.validation_config?.method || 'POST',
                                                                            token_placement: value,
                                                                            token_key: settings.validation_config?.token_key || 'token',
                                                                        }
                                                                    })}
                                                                >
                                                                    <SelectTrigger id="tokenPlacement" className={automationTriggerClass}>
                                                                        <SelectValue />
                                                                    </SelectTrigger>
                                                                    <SelectContent position="popper" align="start" collisionPadding={12} className={automationMenuClass}>
                                                                        <SelectItem value="body_json">Body (JSON)</SelectItem>
                                                                        <SelectItem value="body_form">Body (Form URL Encoded)</SelectItem>
                                                                        <SelectItem value="header">Header</SelectItem>
                                                                        <SelectItem value="query">Query Parameter</SelectItem>
                                                                        <SelectItem value="cookie">Cookie</SelectItem>
                                                                    </SelectContent>
                                                                </Select>
                                                            </div>
                                                            <div className="space-y-2 md:col-span-2">
                                                                <Label htmlFor="tokenKey" className="text-xs">Token Key Name</Label>
                                                                <Input
                                                                    id="tokenKey"
                                                                    type="text"
                                                                    className="text-sm"
                                                                    value={settings.validation_config?.token_key || 'token'}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        validation_config: {
                                                                            ...settings.validation_config!,
                                                                            token_key: e.target.value
                                                                        }
                                                                    })}
                                                                    placeholder="e.g. Authorization, access_token, mat"
                                                                />
                                                                <p className="text-xs text-muted-foreground">The name of the header, cookie, or field that contains the token.</p>
                                                            </div>
                                                        </div>

                                                        <div className="space-y-2">
                                                            <Label htmlFor="staticHeaders" className="text-xs">Static Headers (e.g., Client-ID, User-Agent)</Label>
                                                            <Textarea
                                                                id="staticHeaders"
                                                                className="text-sm font-mono"
                                                                rows={3}
                                                                placeholder={'Client-ID: 12345\nUser-Agent: MyApp/1.0'}
                                                                value={staticHeadersText}
                                                                onChange={(e) => {
                                                                    const newText = e.target.value;
                                                                    setStaticHeadersText(newText);

                                                                    const lines = newText.split('\n');
                                                                    const headers: Record<string, string> = {};
                                                                    lines.forEach(line => {
                                                                        const parts = line.split(':');
                                                                        if (parts.length >= 2) {
                                                                            const key = parts[0].trim();
                                                                            const val = parts.slice(1).join(':').trim();
                                                                            if (key) headers[key] = val;
                                                                        }
                                                                    });
                                                                    setSettings({
                                                                        ...settings,
                                                                        validation_config: {
                                                                            ...settings.validation_config!,
                                                                            static_headers: headers
                                                                        }
                                                                    });
                                                                }}
                                                            />
                                                            <p className="text-xs text-muted-foreground">One header per line. Format: Header-Name: Value</p>
                                                        </div>
                                                    </div>
                                                )}
                                            </div>
                                        </AccordionContent>
                                    </AccordionItem>

                                    <AccordionItem value="email-channel" className="border bg-card rounded-lg px-4">
                                        <AccordionTrigger className="text-base font-semibold hover:no-underline">Email Channel Configuration</AccordionTrigger>
                                        <AccordionContent className="pt-4 pb-4">
                                            <div className="p-4 border border-border rounded bg-muted mb-8 space-y-6">
                                                <div className="space-y-2">
                                                    <Label htmlFor="emailProvider">Email Provider</Label>
                                                    <Select
                                                        value={settings.email_config?.provider_type || 'system'}
                                                        onValueChange={(value: string) => {
                                                            const updated: any = {
                                                                ...settings.email_config,
                                                                provider_type: value as any,
                                                            };
                                                            if (value === 'smtp' && !updated.smtp) {
                                                                updated.smtp = { port: 587 };
                                                            }
                                                            setSettings({ ...settings, email_config: updated });
                                                        }}
                                                    >
                                                        <SelectTrigger id="emailProvider" className={automationTriggerClass}>
                                                            <SelectValue />
                                                        </SelectTrigger>
                                                        <SelectContent position="popper" align="start" collisionPadding={12} className={automationMenuClass}>
                                                            <SelectItem value="system">System Default (Global SMTP/SendGrid)</SelectItem>
                                                            <SelectItem value="smtp">Custom SMTP (Direct Gmail, Outlook, etc.)</SelectItem>
                                                            <SelectItem value="sendgrid">Custom SendGrid API</SelectItem>
                                                        </SelectContent>
                                                    </Select>
                                                    <p className="text-xs text-muted-foreground">
                                                        Choose how emails are sent for this application.
                                                    </p>
                                                </div>

                                                <div className="space-y-2">
                                                    <Label htmlFor="dailyEmailLimit">Daily Email Limit</Label>
                                                    <Input
                                                        id="dailyEmailLimit"
                                                        type="number"
                                                        value={settings.daily_email_limit || 0}
                                                        onChange={(e) => setSettings({ ...settings, daily_email_limit: parseInt(e.target.value) || 0 })}
                                                        placeholder="e.g. 100"
                                                    />
                                                    <p className="text-xs text-muted-foreground">
                                                        Maximum number of emails this application can send per day. Set to 0 for unlimited.
                                                    </p>
                                                </div>

                                                {settings.email_config?.provider_type === 'smtp' && (
                                                    <div className="mt-4 p-4 bg-card border border-border rounded space-y-4">
                                                        <h5 className="font-semibold text-sm text-foreground mb-2">SMTP Settings</h5>
                                                        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                                            <div className="space-y-2">
                                                                <Label htmlFor="smtpHost" className="text-xs">SMTP Host</Label>
                                                                <Input
                                                                    id="smtpHost"
                                                                    type="text"
                                                                    className="text-sm"
                                                                    value={settings.email_config?.smtp?.host || ''}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        email_config: {
                                                                            ...settings.email_config!,
                                                                            smtp: { ...settings.email_config?.smtp, host: e.target.value } as any
                                                                        }
                                                                    })}
                                                                    placeholder="smtp.gmail.com"
                                                                />
                                                            </div>
                                                            <div className="space-y-2">
                                                                <Label htmlFor="smtpPort" className="text-xs">SMTP Port</Label>
                                                                <Input
                                                                    id="smtpPort"
                                                                    type="number"
                                                                    className="text-sm"
                                                                    value={settings.email_config?.smtp?.port || 587}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        email_config: {
                                                                            ...settings.email_config!,
                                                                            smtp: { ...settings.email_config?.smtp, port: parseInt(e.target.value) || 587 } as any
                                                                        }
                                                                    })}
                                                                />
                                                            </div>
                                                            <div className="space-y-2">
                                                                <Label htmlFor="smtpUsername" className="text-xs">Username</Label>
                                                                <Input
                                                                    id="smtpUsername"
                                                                    type="text"
                                                                    className="text-sm"
                                                                    value={settings.email_config?.smtp?.username || ''}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        email_config: {
                                                                            ...settings.email_config!,
                                                                            smtp: { ...settings.email_config?.smtp, username: e.target.value } as any
                                                                        }
                                                                    })}
                                                                />
                                                            </div>
                                                            <div className="space-y-2">
                                                                <Label htmlFor="smtpPassword" className="text-xs">Password / App Password</Label>
                                                                <Input
                                                                    id="smtpPassword"
                                                                    type="password"
                                                                    className="text-sm"
                                                                    value={settings.email_config?.smtp?.password || ''}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        email_config: {
                                                                            ...settings.email_config!,
                                                                            smtp: { ...settings.email_config?.smtp, password: e.target.value } as any
                                                                        }
                                                                    })}
                                                                />
                                                            </div>
                                                            <div className="space-y-2">
                                                                <Label htmlFor="smtpFromEmail" className="text-xs">From Email Address</Label>
                                                                <Input
                                                                    id="smtpFromEmail"
                                                                    type="email"
                                                                    className="text-sm"
                                                                    value={settings.email_config?.smtp?.from_email || ''}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        email_config: {
                                                                            ...settings.email_config!,
                                                                            smtp: { ...settings.email_config?.smtp, from_email: e.target.value } as any
                                                                        }
                                                                    })}
                                                                />
                                                            </div>
                                                            <div className="space-y-2">
                                                                <Label htmlFor="smtpFromName" className="text-xs">From Display Name</Label>
                                                                <Input
                                                                    id="smtpFromName"
                                                                    type="text"
                                                                    className="text-sm"
                                                                    value={settings.email_config?.smtp?.from_name || ''}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        email_config: {
                                                                            ...settings.email_config!,
                                                                            smtp: { ...settings.email_config?.smtp, from_name: e.target.value } as any
                                                                        }
                                                                    })}
                                                                />
                                                            </div>
                                                        </div>
                                                    </div>
                                                )}

                                                {settings.email_config?.provider_type === 'sendgrid' && (
                                                    <div className="mt-4 p-4 bg-card border border-border rounded space-y-4">
                                                        <h5 className="font-semibold text-sm text-foreground mb-2">SendGrid Settings</h5>
                                                        <div className="space-y-4">
                                                            <div className="space-y-2">
                                                                <Label htmlFor="sendgridKey" className="text-xs">SendGrid API Key</Label>
                                                                <Input
                                                                    id="sendgridKey"
                                                                    type="password"
                                                                    className="text-sm"
                                                                    value={settings.email_config?.sendgrid?.api_key || ''}
                                                                    onChange={(e) => setSettings({
                                                                        ...settings,
                                                                        email_config: {
                                                                            ...settings.email_config!,
                                                                            sendgrid: { ...settings.email_config?.sendgrid, api_key: e.target.value } as any
                                                                        }
                                                                    })}
                                                                />
                                                            </div>
                                                            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                                                <div className="space-y-2">
                                                                    <Label htmlFor="sendgridFromEmail" className="text-xs">From Email Address</Label>
                                                                    <Input
                                                                        id="sendgridFromEmail"
                                                                        type="email"
                                                                        className="text-sm"
                                                                        value={settings.email_config?.sendgrid?.from_email || ''}
                                                                        onChange={(e) => setSettings({
                                                                            ...settings,
                                                                            email_config: {
                                                                                ...settings.email_config!,
                                                                                sendgrid: { ...settings.email_config?.sendgrid, from_email: e.target.value } as any
                                                                            }
                                                                        })}
                                                                    />
                                                                </div>
                                                                <div className="space-y-2">
                                                                    <Label htmlFor="sendgridFromName" className="text-xs">From Display Name</Label>
                                                                    <Input
                                                                        id="sendgridFromName"
                                                                        type="text"
                                                                        className="text-sm"
                                                                        value={settings.email_config?.sendgrid?.from_name || ''}
                                                                        onChange={(e) => setSettings({
                                                                            ...settings,
                                                                            email_config: {
                                                                                ...settings.email_config!,
                                                                                sendgrid: { ...settings.email_config?.sendgrid, from_name: e.target.value } as any
                                                                            }
                                                                        })}
                                                                    />
                                                                </div>
                                                            </div>
                                                        </div>
                                                    </div>
                                                )}
                                            </div>
                                        </AccordionContent>
                                    </AccordionItem>

                                    <div className='px-2'>
                                        <div className="text-base font-semibold hover:no-underline">Default Notification Preferences</div>
                                        <div className="pt-4 pb-4">
                                            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                                                <div className="flex items-center space-x-3">
                                                    <Checkbox
                                                        id="emailEnabled"
                                                        checked={settings.default_preferences?.email_enabled ?? true}
                                                        onCheckedChange={(checked: boolean) => setSettings({
                                                            ...settings,
                                                            default_preferences: {
                                                                ...(settings.default_preferences || {}),
                                                                email_enabled: !!checked
                                                            }
                                                        })}
                                                    />
                                                    <Label htmlFor="emailEnabled" className="cursor-pointer max-lg:min-h-11">Email Enabled</Label>
                                                </div>

                                                <div className="flex items-center space-x-3">
                                                    <Checkbox
                                                        id="pushEnabled"
                                                        checked={settings.default_preferences?.push_enabled ?? true}
                                                        onCheckedChange={(checked: boolean) => setSettings({
                                                            ...settings,
                                                            default_preferences: {
                                                                ...(settings.default_preferences || {}),
                                                                push_enabled: !!checked
                                                            }
                                                        })}
                                                    />
                                                    <Label htmlFor="pushEnabled" className="cursor-pointer max-lg:min-h-11">Push Enabled</Label>
                                                </div>

                                                <div className="flex items-center space-x-3">
                                                    <Checkbox
                                                        id="smsEnabled"
                                                        checked={settings.default_preferences?.sms_enabled ?? true}
                                                        onCheckedChange={(checked: boolean) => setSettings({
                                                            ...settings,
                                                            default_preferences: {
                                                                ...(settings.default_preferences || {}),
                                                                sms_enabled: !!checked
                                                            }
                                                        })}
                                                    />
                                                    <Label htmlFor="smsEnabled" className="cursor-pointer max-lg:min-h-11">SMS Enabled</Label>
                                                </div>

                                                <div className="flex items-center space-x-3">
                                                    <Checkbox
                                                        id="whatsappEnabled"
                                                        checked={settings.default_preferences?.whatsapp_enabled !== false}
                                                        onCheckedChange={(checked: boolean) => setSettings({
                                                            ...settings,
                                                            default_preferences: {
                                                                ...(settings.default_preferences || {}),
                                                                whatsapp_enabled: !!checked
                                                            }
                                                        })}
                                                    />
                                                    <Label htmlFor="whatsappEnabled" className="cursor-pointer max-lg:min-h-11">WhatsApp Enabled</Label>
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                </Accordion>
                                <div className="flex justify-end pt-4">
                                    <Button type="submit" className="min-h-11">Save Configuration</Button>
                                </div>
                            </form>
                            <Accordion type="multiple" defaultValue={["sms-channel"]} className="w-full">
                                <AccordionItem value="sms-channel" className="border bg-card rounded-lg px-4">
                                    <AccordionTrigger className="text-base font-semibold hover:no-underline">SMS and OTP</AccordionTrigger>
                                    <AccordionContent className="min-w-0 pt-4 pb-4">
                                        {app && <SMSConnection key={messagingScope} appId={app.app_id} channel="sms" environmentId={messagingEnvironment} onChanged={async () => {}} />}
                                    </AccordionContent>
                                </AccordionItem>
                            </Accordion>
                        </CardContent>
                    </Card>
                )}

                {/* Digest Rules Tab */}
                {activeTab === 'digest-rules' && app && (
                    <div className="space-y-6">
                        <Card>
                            <CardContent className="pt-6">
                                <div className="flex items-start gap-4">
                                    <div className="rounded-lg bg-primary/10 p-3 shrink-0">
                                        <Timer className="h-6 w-6 text-primary" />
                                    </div>
                                    <div className="space-y-3">
                                        <div>
                                            <h3 className="font-semibold text-lg">What are Digest Rules?</h3>
                                            <p className="text-muted-foreground text-sm mt-1">
                                                Digest rules <strong>batch multiple notifications together</strong> instead of sending them one by one.
                                                Think of it like a mailbox, instead of delivering every letter the moment it arrives,
                                                you collect them and deliver once at a set interval.
                                            </p>
                                        </div>
                                        <div className="grid sm:grid-cols-3 gap-3 text-sm">
                                            <div className="rounded-md border p-3 space-y-1">
                                                <div className="font-medium flex items-center gap-1.5"><Zap className="h-3.5 w-3.5 text-amber-500" /> Without Digest</div>
                                                <p className="text-muted-foreground text-xs">20 events = 20 separate emails sent instantly. That's noisy.</p>
                                            </div>
                                            <div className="rounded-md border p-3 space-y-1">
                                                <div className="font-medium flex items-center gap-1.5"><Mail className="h-3.5 w-3.5 text-blue-500" /> With Digest</div>
                                                <p className="text-muted-foreground text-xs">20 events = 1 consolidated email sent after the time window ends.</p>
                                            </div>
                                            <div className="rounded-md border p-3 space-y-1">
                                                <div className="font-medium flex items-center gap-1.5"><Route className="h-3.5 w-3.5 text-green-500" /> How It Works</div>
                                                <p className="text-muted-foreground text-xs">Set a <code className="bg-muted px-1 rounded">digest_key</code> in your notification metadata. Matching notifications are batched and sent after the window expires.</p>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>
                        <DigestRulesList key={messagingScope} apiKey={messagingApiKey} appId={app.app_id} canWrite={canWriteMessaging} embedded />
                    </div>
                )}

                {/* Schedules Tab */}
                {activeTab === 'schedules' && app && (
                    <SchedulesList canWrite={canWriteMessaging} key={messagingScope} apiKey={messagingApiKey} embedded />
                )}

                {/* Topics Tab */}
                {activeTab === 'topics' && app && (
                    <TopicsList canWrite={canWriteMessaging} key={messagingScope} apiKey={messagingApiKey} embedded />
                )}

                {/* Workflows Tab */}
                {activeTab === 'workflows' && app && (
                    <WorkflowsList canWrite={canWriteMessaging} key={messagingScope} apiKey={messagingApiKey} appId={app.app_id} embedded />
                )}

                {/* Team Tab */}
                {activeTab === 'team' && app && (
                    <AppTeam appId={app.app_id} canManage={canManageApp} />
                )}

                {/* Providers Tab */}
                {activeTab === 'providers' && app && (
                    <AppProviders appId={app.app_id} canManage={canManageApp} />
                )}

                {/* Import Tab */}
                {activeTab === 'import' && app && canManageApp && (
                    <AppImport key={app.app_id} appId={app.app_id} appName={app.app_name} />
                )}

                {/* Environments Tab */}
                {activeTab === 'environments' && app && (
                    <AppEnvironments
                        key={`${app.app_id}:${isOwner}`}
                        isOwner={isOwner}
                        appId={app.app_id}
                        currentApiKey={messagingApiKey}
                        currentEnvironmentId={messagingEnvironment}
                        onApiKeyChange={(_apiKey, envName,envId) => {
                            setMessagingEnvironment(envId);
                            toast.success(`Switched to ${envName} environment`);
                            // Re-fetch app details to reflect the new API key context
                            fetchAppDetails();
                        }}
                    />
                )}

                {/* Business Billing Tab */}
                {activeTab === 'biz-billing' && app && (
                    <AppBizBilling apiKey={app.api_key} appId={app.app_id} role={app.role} ownerId={app.admin_user_id} />
                )}

                {/* Integration Tab */}
                {activeTab === 'integration' && (
                    <div className="space-y-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>API Credentials</CardTitle>
                                <p className="text-sm text-muted-foreground">Keep API keys on your backend. The app ID identifies your app; it does not authenticate requests. <a href="/docs/getting-started" className="flex min-h-11 w-fit max-w-full items-center underline">Integration guide</a></p>
                            </CardHeader>
                            <CardContent>
                                {!isOwner ? (
                                    <p className="text-sm text-muted-foreground">Only the application owner can manage API keys.</p>
                                ) : (
                                    <div className="space-y-2">
                                        <Label htmlFor="apiKey">API Key</Label>
                                        <div className="flex flex-col sm:flex-row gap-2">
                                            <div className="relative flex-1">
                                                <Input
                                                    id="apiKey"
                                                    type={showApiKey ? "text" : "password"}
                                                    value={revealedApiKey || "Stored securely (owner access required)"}
                                                    readOnly
                                                    className="bg-muted border-border text-muted-foreground min-h-11 pr-28"
                                                />
                                                <div className="absolute right-2 top-1/2 -translate-y-1/2 flex gap-1">
                                                    <Button
                                                        type="button"
                                                        variant="ghost"
                                                        size="sm"
                                                        aria-label="Copy API key"
                                                        onClick={async () => {
                                                            try {
                                                                const key = revealedApiKey || await applicationsAPI.revealKey(app.app_id);
                                                                await navigator.clipboard.writeText(key);
                                                                setCopied(true);
                                                                toast.success('API key copied to clipboard!');
                                                                setTimeout(() => setCopied(false), 2000);
                                                            } catch (err) {
                                                                toast.error('Failed to copy API key');
                                                            }
                                                        }}
                                                        className="h-11 w-11 p-0"
                                                    >
                                                        {copied ? (
                                                            <Check className="h-4 w-4 text-green-600" />
                                                        ) : (
                                                            <Copy className="h-4 w-4" />
                                                        )}
                                                    </Button>
                                                    <button
                                                        type="button"
                                                        onClick={async () => {
                                                            const request = ++revealRequest.current;
                                                            if (showApiKey) {
                                                                setShowApiKey(false);
                                                                setRevealedApiKey('');
                                                                return;
                                                            }
                                                            try {
                                                                const key = await applicationsAPI.revealKey(app.app_id);
                                                                if (request !== revealRequest.current) return;
                                                                setRevealedApiKey(key);
                                                                setShowApiKey(true);
                                                            } catch {
                                                                toast.error('Unable to reveal the API key.');
                                                            }
                                                        }}
                                                        className="min-h-11 min-w-11 text-foreground text-xs font-semibold hover:underline px-2"
                                                    >
                                                        {showApiKey ? 'Hide' : 'Show'}
                                                    </button>
                                                </div>
                                            </div>
                                            <Button
                                                type="button"
                                                variant="secondary" className="min-h-11"
                                                onClick={() => setConfirmAction('regenerate-key')}
                                            >
                                                Regenerate
                                            </Button>
                                        </div>
                                        <p className="text-xs text-muted-foreground">
                                            Only the application owner can reveal or copy this key. Dashboard access does not require it.
                                        </p>
                                    </div>
                                )}
                            </CardContent>
                        </Card>

                        {isOwner && <>
                            <Card className="border-red-300">
                                <CardHeader>
                                    <CardTitle className="text-red-800 dark:text-red-200">Danger Zone</CardTitle>
                                </CardHeader>
                                <CardContent>
                                    <p className="mb-4 text-muted-foreground text-sm">
                                        Deleting this application will remove all associated data. This action is irreversible.
                                    </p>
                                    <Button className="min-h-11 text-red-800 dark:text-red-200" onClick={() => setConfirmAction('delete-app')} variant="destructive">
                                        Delete Application
                                    </Button>
                                </CardContent>
                            </Card>

                            <ConfirmDeleteDialog
                                open={confirmAction === 'regenerate-key'}
                                onOpenChange={(open) => {
                                    if (!open) setConfirmAction(null);
                                }}
                                title="Regenerate API Key"
                                description="Are you sure? The old key will immediately stop working."
                                confirmLabel="Regenerate"
                                confirmVariant="default"
                                loading={confirmLoading}
                                onConfirm={handleRegenerateKey}
                            />

                            <ConfirmDeleteDialog
                                open={confirmAction === 'delete-app'}
                                onOpenChange={(open) => {
                                    if (!open) setConfirmAction(null);
                                }}
                                title="Delete Application"
                                description="Are you sure? This cannot be undone."
                                confirmLabel="Delete Application"
                                confirmVariant="destructive"
                                loading={confirmLoading}
                                onConfirm={handleDeleteApp}
                            />
                        </>}
                    </div>
                )}
            </div>
            </Suspense>
        </div>
    );
};

export default function AppDetail() {
    const { id } = useParams<{ id: string }>();
    const { user } = useAuth();
    const [params] = useSearchParams();
    if (params.get('tab') === 'billing') return <Navigate to={accountBillingHref(id)} replace />;
    return <AppDetailContent key={`${user?.user_id}:${id}`} currentUserId={user?.user_id} />;
}
