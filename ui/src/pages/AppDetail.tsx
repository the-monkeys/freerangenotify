import { channelSettingsPatch } from "../lib/channelSettingsPatch";
import React, { lazy, Suspense, useEffect, useState, useCallback, useRef } from 'react';
import { Navigate, useParams, useNavigate, useSearchParams } from 'react-router-dom';
import { applicationsAPI, providersAPI, workflowsAPI,channelConnectionsAPI,type ChannelConnectionView } from '../services/api';
import type { Application, ApplicationSettings, Workflow as WorkflowType } from '../types';

import { Button } from '../components/ui/button';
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
const WhatsAppConnect = lazy(() => import('../components/whatsapp/WhatsAppConnect'));
const ChannelConnections = lazy(() => import('../components/whatsapp/ChannelConnections'));
const WhatsAppTemplates = lazy(() => import('./whatsapp/WhatsAppTemplates'));
const WhatsAppRichTemplates = lazy(() => import('./whatsapp/WhatsAppRichTemplates'));
const WhatsAppConversations = lazy(() => import('./whatsapp/WhatsAppConversations'));
const TwilioWhatsAppTemplates = lazy(() => import('./whatsapp/TwilioWhatsAppTemplates'));
const AppBizBilling = lazy(() => import('../components/AppBizBilling'));

const AppDetailContent: React.FC = () => {
    const { id } = useParams<{ id: string }>();
    const navigate = useNavigate();
    const [searchParams, setSearchParams] = useSearchParams();
    const { setAppId: setNavAppId, setAppName: setNavAppName, setUnreadCount: setNavUnreadCount } = useAppNav();
    const [app, setApp] = useState<Application | null>(null);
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
	const messagingScope=`${id}:${messagingEnvironment}`;
	const [messagingBinding,setMessagingBinding]=useState<{scope:string;key:string}|null>(null);
	const captureMessagingBinding=useCallback((view:ChannelConnectionView)=>setMessagingBinding({scope:messagingScope,key:[view.id,view.effective_revision??view.revision,view.provider,view.account_id,view.sender_id,view.environment_id].join(':')}),[messagingScope]);
	const messagingBindingKey=messagingBinding?.scope===messagingScope?messagingBinding.key:null;
	const refreshMessaging=async()=>{setMessagingBinding(null);await fetchAppDetails();if(id){const view=await channelConnectionsAPI.get(id,'whatsapp',messagingEnvironment);captureMessagingBinding(view);}};
    const messagingApiKey=messagingEnvironment==='default' ? app?.api_key||'' : `dashboard:${id}:${messagingEnvironment}`;
    const setMessagingEnvironment=(environment:string)=>{const next=new URLSearchParams(searchParams);next.set('environment',environment);setSearchParams(next,{replace:true});};
    const activeTab: TabId = tabParam && VALID_TABS.includes(tabParam) ? tabParam : 'overview';

    // Local state for editing
    const [appName, setAppName] = useState('');
    const [description, setDescription] = useState('');
    const [overviewSaving, setOverviewSaving] = useState(false);
    const overviewSaveInFlight = useRef(false);
    const [webhookUrl, setWebhookUrl] = useState('');
    const [settings, setSettings] = useState<ApplicationSettings>({});
    const [webhooks, setWebhooks] = useState<Record<string, string>>({});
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

    // Fetch webhook endpoints from registered providers
    const fetchWebhookEndpoints = async () => {
        if (!id) return;
        try {
            const providers = await providersAPI.list(id);
            const webhookMap: Record<string, string> = {};
            (providers || []).filter(p => p.channel === 'webhook' && p.active).forEach(p => {
                webhookMap[p.name] = p.webhook_url;
            });
            setWebhooks(webhookMap);
        } catch {
            // Providers may not be available, keep empty
        }
    };
    const [staticHeadersText, setStaticHeadersText] = useState('');
    const [eventMappingText, setEventMappingText] = useState('');
    const [showApiKey, setShowApiKey] = useState(false);
    const [revealedApiKey, setRevealedApiKey] = useState("");
    const [copied, setCopied] = useState(false);
    const [, setUnreadCountLocal] = useState(0);
    const [confirmAction, setConfirmAction] = useState<'regenerate-key' | 'delete-app' | null>(null);
    const [confirmLoading, setConfirmLoading] = useState(false);

    const { data: workflowsData } = useApiQuery(
        () => workflowsAPI.list(app!.api_key, 100, 0),
        [app?.api_key, activeTab],
        {
            enabled: !!app?.api_key && activeTab === 'settings',
            cacheKey: `app-workflows-settings-${app?.app_id}`
        }
    );
    const workflows: WorkflowType[] = workflowsData?.workflows ?? [];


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

    useEffect(() => {
        if (!id) return;
        let ignore = false;
        const doFetch = async () => {
            setLoading(true);
            try {
                const appData = await applicationsAPI.get(id);
                if (ignore) return;
                setApp(appData);
                setAppName(appData.app_name);
                setNavAppName(appData.app_name);
                setDescription(appData.description || '');
                setWebhookUrl(appData.webhook_url || '');
                setSettings(appData.settings || {});
                fetchWebhookEndpoints();
                localStorage.setItem('last_api_key', appData.api_key);
                localStorage.setItem('last_app_id', appData.app_id);
                localStorage.setItem('last_app_name', appData.app_name);
                window.dispatchEvent(new CustomEvent('app-name-updated', { detail: appData.app_name }));
                const text = Object.entries(appData.settings?.validation_config?.static_headers || {})
                    .map(([k, v]) => `${k}: ${v}`).join('\n');
                setStaticHeadersText(text);
                setEventMappingText(JSON.stringify(appData.settings?.inbound_webhook_config?.event_mapping || {}, null, 2));

            } catch (error) {
                console.error('Failed to fetch app details:', error);
            } finally {
                if (!ignore) setLoading(false);
            }
        };
        doFetch();
        return () => { ignore = true; };
    }, [id]);


    const fetchAppDetails = async () => {
        if (!alive.current || !id) return;
        setLoading(true);
        try {
            const appData = await applicationsAPI.get(id);
            if (!alive.current) return;
            setApp(appData);
            if (!overviewDirtyRef.current) {
                setAppName(appData.app_name);
                setDescription(appData.description || '');
            }
            setNavAppName(appData.app_name);
            setWebhookUrl(appData.webhook_url || '');
            setSettings(appData.settings || {});
            // Fetch webhook endpoints from providers
            fetchWebhookEndpoints();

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
        if (!id || overviewSaveInFlight.current) return;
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
        if (!id) return;
        setConfirmLoading(true);
        try {
            await applicationsAPI.regenerateKey(id);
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
        if (!id) return;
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
            fetchWebhookEndpoints();
        }
    }, [activeTab, id]);

    if (loading || (app && app.app_id !== id)) return <div className="flex justify-center items-center min-h-screen"><Spinner /></div>;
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
                                    <Button variant="outline" size="sm" aria-label="Copy application ID" title="Copy application ID" onClick={() => {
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
                                            type="text"
                                            value={appName}
                                            disabled={overviewSaving}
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
                                            onChange={(e) => setDescription(e.target.value)}
                                        />
                                    </div>

                                    <div className="flex items-center justify-end gap-3">
                                        {overviewDirty && <p role="status" className="text-xs text-muted-foreground">Unsaved changes</p>}
                                        <Button type="submit" disabled={overviewSaving} className='w-24'>{overviewSaving ? 'Saving...' : 'Save'}</Button>
                                    </div>
                                </form>
                            </CardContent>
                        </Card>
                        <Suspense fallback={<div role="status" className="p-6 text-sm text-muted-foreground">Loading integration samples...</div>}>
                            <AppCodeSamples appId={app.app_id} apiKey={app.api_key} />
                        </Suspense>
                    </>
                )}

                {app && activeTab === 'users' && (
                    <AppUsers key={messagingScope} apiKey={messagingApiKey} />
                )}
                {app && activeTab === 'templates' && (
                    <AppTemplates key={messagingScope} appId={app.app_id} apiKey={messagingApiKey} environmentId={messagingEnvironment} webhooks={webhooks} />
                )}
                {app && activeTab === 'browse-library' && (
                    <TemplateLibrary key={messagingScope} />
                )}
                {app && activeTab === 'notifications' && (
                    <AppNotifications key={messagingScope} apiKey={messagingApiKey} webhooks={webhooks} onUnreadCount={handleUnreadCount} ownerPhoneVerified={app.owner_phone_verified} ownerUserId={app.admin_user_id} onOwnerPhoneVerified={refreshOwnerPhoneStatus} />
                )}

                {activeTab === 'files' && (
                    <AppFiles key={messagingScope} apiKey={messagingApiKey} />
                )}

                {app && activeTab === 'whatsapp' && (
                    <div className="space-y-8">
                        <Card>
                            <CardHeader><CardTitle role="heading" aria-level={2}>WhatsApp — Upcoming</CardTitle></CardHeader>
                            <CardContent><p className="text-sm text-muted-foreground">The WhatsApp experience is planned for a future release. Existing connections and messaging continue to work.</p></CardContent>
                        </Card>
                        <ChannelConnections appId={app.app_id} environmentId={messagingEnvironment} onEnvironmentChange={setMessagingEnvironment} onChanged={refreshMessaging} onWhatsAppLoaded={captureMessagingBinding}/>
                        {messagingEnvironment==='default'&&<WhatsAppConnect appId={app.app_id} onChanged={refreshMessaging}/>}
                        {messagingBindingKey!==null&&<React.Fragment key={messagingBindingKey}>
                        <TwilioWhatsAppTemplates apiKey={messagingApiKey} appId={app.app_id} bindingKey={messagingBindingKey}/>
                        <WhatsAppTemplates apiKey={messagingApiKey} appId={app.app_id} bindingKey={messagingBindingKey}/>
                        <WhatsAppRichTemplates apiKey={messagingApiKey} appId={app.app_id} bindingKey={messagingBindingKey}/>
                        <WhatsAppConversations apiKey={messagingApiKey} appId={app.app_id} />
                        </React.Fragment>}
						<p className="text-sm text-muted-foreground">Automatic WhatsApp replies are currently unavailable. Configure an inbound workflow or use the inbox to reply.</p>
                    </div>
                )}

                {activeTab === 'settings' && (
                    <Card>
                        <CardHeader>
                            <CardTitle>Configuration</CardTitle>
                            <p className="text-muted-foreground text-sm">
                                Manage configuration for this application.
                            </p>
                        </CardHeader>
                        <CardContent>
                            <form
                                onSubmit={async (e) => {
                                    e.preventDefault();
                                    try {
                                        // Validate event mapping JSON before save (if Inbound Webhooks section exists)
                                        if (workflows.length > 0 && eventMappingText.trim()) {
                                            try {
                                                const parsed = JSON.parse(eventMappingText);
                                                if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
                                                    toast.error('Event mapping must be a JSON object');
                                                    return;
                                                }
                                            } catch {
                                                toast.error('Event mapping must be valid JSON');
                                                return;
                                            }
                                        }
                                        await applicationsAPI.updateSettings(id!, { ...channelSettingsPatch(app.settings || {}, settings), settings_revision: app.updated_at });
                                        await fetchAppDetails();
                                        setEventMappingText(JSON.stringify(settings.inbound_webhook_config?.event_mapping || {}, null, 2));
                                        toast.success('Settings saved successfully!');
                                    } catch (err: any) {
                                        toast.error('Error saving settings: ' + (err.response?.data?.message || err.message));
                                    }
                                }}
                                className="space-y-4"
                            >
                                <Accordion type="multiple" defaultValue={["core-settings", "auth-security", "email-channel", "whatsapp-channel"]} className="w-full space-y-4">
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
                                                        <Label htmlFor="enableWebhooks" className="font-medium cursor-pointer">
                                                            Enable Webhooks
                                                        </Label>
                                                    </div>
                                                    <div className="flex items-center space-x-3">
                                                        <Checkbox
                                                            id="enableAnalytics"
                                                            checked={!!settings.enable_analytics}
                                                            onCheckedChange={(checked) => setSettings({ ...settings, enable_analytics: !!checked })}
                                                        />
                                                        <Label htmlFor="enableAnalytics" className="font-medium cursor-pointer">
                                                            Enable Analytics
                                                        </Label>
                                                    </div>
                                                </div>
                                            </div>
                                        </AccordionContent>
                                    </AccordionItem>

                                    {workflows.length > 0 && (
                                        <AccordionItem value="workflow-hooks" className="border bg-card rounded-lg px-4">
                                            <AccordionTrigger className="text-base font-semibold hover:no-underline">Workflow Hooks</AccordionTrigger>
                                            <AccordionContent className="pt-4 pb-4">
                                                <div className="space-y-2">
                                                    <Label htmlFor="onUserCreated">On User Created Workflow</Label>
                                                    <Select
                                                        value={settings.on_user_created_trigger_id || 'none'}
                                                        onValueChange={(val) => setSettings({ ...settings, on_user_created_trigger_id: val === 'none' ? '' : val })}
                                                    >
                                                        <SelectTrigger id="onUserCreated">
                                                            <SelectValue placeholder="None" />
                                                        </SelectTrigger>
                                                        <SelectContent>
                                                            <SelectItem value="none">None</SelectItem>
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

                                    {workflows.length > 0 && (
                                        <AccordionItem value="inbound-webhooks" className="border bg-card rounded-lg px-4">
                                            <AccordionTrigger className="text-base font-semibold hover:no-underline">Inbound Webhooks (Phase 7)</AccordionTrigger>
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
                                                                    const parsed = JSON.parse(raw || '{}');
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
                                                        <p className="text-xs text-muted-foreground">Map event names to workflow trigger_ids. POST body: {"{ \"event\": \"...\", \"user_id\": \"external_id or email\", \"payload\": {...} }"}</p>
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
                                                                    <SelectTrigger className="text-sm">
                                                                        <SelectValue />
                                                                    </SelectTrigger>
                                                                    <SelectContent>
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
                                                                    <SelectTrigger className="text-sm">
                                                                        <SelectValue />
                                                                    </SelectTrigger>
                                                                    <SelectContent>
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
                                                        <SelectTrigger id="emailProvider">
                                                            <SelectValue />
                                                        </SelectTrigger>
                                                        <SelectContent>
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

                                    <AccordionItem value="whatsapp-channel" className="border bg-card rounded-lg px-4">
                                        <AccordionTrigger className="text-base font-semibold hover:no-underline">WhatsApp Channel Configuration</AccordionTrigger>
                                        <AccordionContent className="pt-4 pb-4">
                                            <div className="mb-4 p-3 rounded-lg bg-blue-50 dark:bg-blue-950 border border-blue-200 dark:border-blue-800">
                                                <p className="text-sm text-blue-800 dark:text-blue-200">
                                                    Meta WhatsApp Business setup is an upcoming feature: <button type="button" disabled aria-disabled="true" className="cursor-not-allowed font-medium">WhatsApp tab (Upcoming)</button>.
                                                    The settings below are for Twilio WhatsApp only.
                                                </p>
                                            </div>
                                            <div className="p-4 border border-border rounded bg-muted mb-8 space-y-6">
                                                <p className="text-sm text-muted-foreground">
                                                    Configure per-app Twilio WhatsApp credentials. Leave empty to use system defaults.
                                                </p>
                                                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                                    <div className="space-y-2">
                                                        <Label htmlFor="waAccountSid">Twilio Account SID</Label>
                                                        <Input
                                                            id="waAccountSid"
                                                            type="password"
                                                            className="text-sm"
                                                            value={settings.whatsapp_config?.account_sid || ''}
                                                            onChange={(e) => setSettings({
                                                                ...settings,
                                                                whatsapp_config: {
                                                                    ...settings.whatsapp_config,
                                                                    account_sid: e.target.value
                                                                } as any
                                                            })}
                                                            placeholder="ACxxxxxxxxxxxxx"
                                                        />
                                                    </div>
                                                    <div className="space-y-2">
                                                        <Label htmlFor="waAuthToken">Twilio Auth Token</Label>
                                                        <Input
                                                            id="waAuthToken"
                                                            type="password"
                                                            className="text-sm"
                                                            value={settings.whatsapp_config?.auth_token || ''}
                                                            placeholder={settings.secret_configured?.["whatsapp_config.auth_token"] ? "Configured — leave blank to keep" : "Enter auth token"}
                                                            onChange={(e) => setSettings({
                                                                ...settings,
                                                                whatsapp_config: {
                                                                    ...settings.whatsapp_config,
                                                                    auth_token: e.target.value
                                                                } as any
                                                            })}
                                                        />
                                                    </div>
                                                </div>
                                                <div className="space-y-2">
                                                    <Label htmlFor="waFromNumber">WhatsApp From Number</Label>
                                                    <Input
                                                        id="waFromNumber"
                                                        className="text-sm"
                                                        value={settings.whatsapp_config?.from_number || ''}
                                                        onChange={(e) => setSettings({
                                                            ...settings,
                                                            whatsapp_config: {
                                                                ...settings.whatsapp_config,
                                                                from_number: e.target.value
                                                            } as any
                                                        })}
                                                        placeholder="+14155238886"
                                                    />
                                                    <p className="text-xs text-muted-foreground">
                                                        Your Twilio WhatsApp-enabled number. The &quot;whatsapp:&quot; prefix is added automatically.
                                                    </p>
                                                </div>
                                            </div>
                                        </AccordionContent>
                                    </AccordionItem>

                                    <AccordionItem value="sms-channel" className="border bg-card rounded-lg px-4">
                                        <AccordionTrigger className="text-base font-semibold hover:no-underline">SMS Channel Configuration</AccordionTrigger>
                                        <AccordionContent className="pt-4 pb-4">
                                            <div className="p-4 border border-border rounded bg-muted mb-8 space-y-6">
                                                <p className="text-sm text-muted-foreground">
                                                    Configure per-app Twilio SMS credentials. Leave empty to use system defaults.
                                                </p>
                                                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                                    <div className="space-y-2">
                                                        <Label htmlFor="smsAccountSid">Twilio Account SID</Label>
                                                        <Input
                                                            id="smsAccountSid"
                                                            type="password"
                                                            className="text-sm"
                                                            value={settings.sms_config?.account_sid || ''}
                                                            onChange={(e) => setSettings({
                                                                ...settings,
                                                                sms_config: {
                                                                    ...settings.sms_config,
                                                                    account_sid: e.target.value
                                                                } as any
                                                            })}
                                                            placeholder="ACxxxxxxxxxxxxx"
                                                        />
                                                    </div>
                                                    <div className="space-y-2">
                                                        <Label htmlFor="smsAuthToken">Twilio Auth Token</Label>
                                                        <Input
                                                            id="smsAuthToken"
                                                            type="password"
                                                            className="text-sm"
                                                            value={settings.sms_config?.auth_token || ''}
                                                            placeholder={settings.secret_configured?.["sms_config.auth_token"] ? "Configured — leave blank to keep" : "Enter auth token"}
                                                            onChange={(e) => setSettings({
                                                                ...settings,
                                                                sms_config: {
                                                                    ...settings.sms_config,
                                                                    auth_token: e.target.value
                                                                } as any
                                                            })}
                                                        />
                                                    </div>
                                                </div>
                                                <div className="space-y-2">
                                                    <Label htmlFor="smsFromNumber">SMS From Number</Label>
                                                    <Input
                                                        id="smsFromNumber"
                                                        className="text-sm"
                                                        value={settings.sms_config?.from_number || ''}
                                                        onChange={(e) => setSettings({
                                                            ...settings,
                                                            sms_config: {
                                                                ...settings.sms_config,
                                                                from_number: e.target.value
                                                            } as any
                                                        })}
                                                        placeholder="+1234567890"
                                                    />
                                                    <p className="text-xs text-muted-foreground">
                                                        Your Twilio SMS-enabled phone number.
                                                    </p>
                                                </div>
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
                                                    <Label htmlFor="emailEnabled" className="cursor-pointer">Email Enabled</Label>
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
                                                    <Label htmlFor="pushEnabled" className="cursor-pointer">Push Enabled</Label>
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
                                                    <Label htmlFor="smsEnabled" className="cursor-pointer">SMS Enabled</Label>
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
                                                    <Label htmlFor="whatsappEnabled" className="cursor-pointer">WhatsApp Enabled</Label>
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                </Accordion>
                                <div className="flex justify-end pt-4">
                                    <Button type="submit">Save Configuration</Button>
                                </div>
                            </form>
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
                        <DigestRulesList key={messagingScope} apiKey={messagingApiKey} embedded />
                    </div>
                )}

                {/* Schedules Tab */}
                {activeTab === 'schedules' && app && (
                    <SchedulesList key={messagingScope} apiKey={messagingApiKey} embedded />
                )}

                {/* Topics Tab */}
                {activeTab === 'topics' && app && (
                    <TopicsList key={messagingScope} apiKey={messagingApiKey} embedded />
                )}

                {/* Workflows Tab */}
                {activeTab === 'workflows' && app && (
                    <WorkflowsList key={messagingScope} apiKey={messagingApiKey} embedded />
                )}

                {/* Team Tab */}
                {activeTab === 'team' && app && (
                    <AppTeam appId={app.app_id} />
                )}

                {/* Providers Tab */}
                {activeTab === 'providers' && app && (
                    <AppProviders appId={app.app_id} />
                )}

                {/* Import Tab */}
                {activeTab === 'import' && app && (
                    <AppImport appId={app.app_id} appName={app.app_name} />
                )}

                {/* Environments Tab */}
                {activeTab === 'environments' && app && (
                    <AppEnvironments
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
                                <p className="text-sm text-muted-foreground">Keep API keys on your backend. The app ID identifies your app; it does not authenticate requests. <a href="/docs/getting-started" className="underline">Integration guide</a></p>
                            </CardHeader>
                            <CardContent>
                                <div className="space-y-2 mb-6">
                                    <Label htmlFor="apiKey">API Key</Label>
                                    <div className="flex flex-col sm:flex-row gap-2">
                                        <div className="relative flex-1">
                                            <Input
                                                id="apiKey"
                                                type={showApiKey ? "text" : "password"}
                                                value={revealedApiKey || "Stored securely — owner access required"}
                                                readOnly
                                                className="bg-muted border-border text-muted-foreground pr-24"
                                            />
                                            <div className="absolute right-2 top-1/2 -translate-y-1/2 flex gap-1">
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={async () => {
                                                        try {
                                                            const key = revealedApiKey || await applicationsAPI.revealKey(app.app_id);
                                                            setRevealedApiKey(key);
                                                            await navigator.clipboard.writeText(key);
                                                            setCopied(true);
                                                            toast.success('API key copied to clipboard!');
                                                            setTimeout(() => setCopied(false), 2000);
                                                        } catch (err) {
                                                            toast.error('Failed to copy API key');
                                                        }
                                                    }}
                                                    className="h-8 w-8 p-0"
                                                >
                                                    {copied ? (
                                                        <Check className="h-4 w-4 text-green-600" />
                                                    ) : (
                                                        <Copy className="h-4 w-4" />
                                                    )}
                                                </Button>
                                                <button
                                                    type="button"
                                                    onClick={async () => { if (showApiKey) { setShowApiKey(false); setRevealedApiKey(""); return; } try { setRevealedApiKey(await applicationsAPI.revealKey(app.app_id)); setShowApiKey(true); } catch { toast.error("Only the application owner can reveal the API key"); } }}
                                                    className="text-foreground text-xs font-semibold hover:underline px-2"
                                                >
                                                    {showApiKey ? 'Hide' : 'Show'}
                                                </button>
                                            </div>
                                        </div>
                                        <Button
                                            type="button"
                                            variant="secondary"
                                            onClick={() => setConfirmAction('regenerate-key')}
                                        >
                                            Regenerate
                                        </Button>
                                    </div>
                                    <p className="text-xs text-muted-foreground">
                                        Only the application owner can reveal or copy this key. Dashboard access does not require it.
                                    </p>
                                </div>
                            </CardContent>
                        </Card>

                        <Card className="border-red-300">
                            <CardHeader>
                                <CardTitle className="text-red-600">Danger Zone</CardTitle>
                            </CardHeader>
                            <CardContent>
                                <p className="mb-4 text-muted-foreground text-sm">
                                    Deleting this application will remove all associated data. This action is irreversible.
                                </p>
                                <Button onClick={() => setConfirmAction('delete-app')} variant="destructive">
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
    return <AppDetailContent key={`${user?.user_id}:${id}`} />;
}
