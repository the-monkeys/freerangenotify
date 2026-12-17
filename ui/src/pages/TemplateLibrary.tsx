import { useEffect, useMemo, useState, useRef } from 'react';
import { useParams, useNavigate, useSearchParams } from 'react-router-dom';
import { applicationsAPI, templatesAPI } from '../services/api';
import type { Template } from '../types';
import { Button } from '../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Badge } from '../components/ui/badge';
import { Input } from '../components/ui/input';
import { Skeleton } from '../components/ui/skeleton';
import { SlidePanel } from '../components/ui/slide-panel';
import { Tabs, TabsList, TabsTrigger } from '../components/ui/tabs';
import { useAppNav } from '../contexts/AppNavContext';
import { expireApiQueryCache } from '../hooks/use-api-query';
import { EmailPreviewViewport } from '../components/templates/EmailPreviewViewport';
import { sanitizeInlinePreview } from '../lib/templatePreviewSecurity';
import { toast } from 'sonner';
import { ArrowLeft, Camera, Loader2, Mail, Mic, MoreVertical, Paperclip, Phone, Smile, Video, Bell, MessageSquare, Globe, Radio, Webhook } from 'lucide-react';

const channelMeta: Record<string, { icon: React.ReactNode; label: string }> = {
    email: { icon: <Mail className="h-4 w-4" />, label: 'Email' },
    push: { icon: <Bell className="h-4 w-4" />, label: 'Push' },
    sms: { icon: <MessageSquare className="h-4 w-4" />, label: 'SMS' },
    webhook: { icon: <Webhook className="h-4 w-4" />, label: 'Webhook' },
    in_app: { icon: <Globe className="h-4 w-4" />, label: 'In-App' },
    sse: { icon: <Radio className="h-4 w-4" />, label: 'SSE' },
};

const formatCategory = (category: string) =>
    category.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());

function extractWhatsAppBody(rendered: string): string {
    if (!rendered) return '';

    const bodyMatch = rendered.match(/<body[^>]*>([\s\S]*?)<\/body>/i);
    const fromBody = bodyMatch?.[1] ?? rendered;

    return fromBody
        .replace(/<script[\s\S]*?<\/script>/gi, '')
        .replace(/<style[\s\S]*?<\/style>/gi, '')
        .trim();
}

function getWhatsAppMediaUrl(template: Template): string {
    const sampleData = template.metadata?.sample_data as Record<string, unknown> | undefined;
    if (!sampleData || typeof sampleData !== 'object' || Array.isArray(sampleData)) return '';

    const value =
        sampleData.media_url ||
        sampleData.image_url ||
        sampleData.image ||
        sampleData.img_url ||
        '';

    return value == null ? '' : String(value);
}

function getWhatsAppMediaUrlFromDefaults(defaults: Record<string, string>): string {
    return (
        defaults.media_url ||
        defaults.image_url ||
        defaults.image ||
        defaults.img_url ||
        ''
    );
}

function applyDefaultsToTemplateBody(body: string, defaults: Record<string, string>): string {
    if (!body) return body;

    return body.replace(/{{\s*\.?([\w]+)\s*}}/g, (match, variable: string) => {
        if (Object.prototype.hasOwnProperty.call(defaults, variable)) {
            return defaults[variable] ?? '';
        }
        return match;
    });
}

function WhatsAppMobilePreview({
    rendered,
    mediaUrl,
    compact = false,
}: {
    rendered: string;
    mediaUrl?: string;
    compact?: boolean;
}) {
    const timeString = new Date().toLocaleTimeString([], {
        hour: '2-digit',
        minute: '2-digit',
        hour12: true,
    });

    const applicationName = localStorage.getItem('last_app_name') || 'FreeRange Notify';
    const bubbleHtml = extractWhatsAppBody(rendered);
    const hasHtml = /<[^>]+>/.test(bubbleHtml);
    const showMedia = !!mediaUrl && /^(https?:)?\/\//i.test(mediaUrl);

    return (
        <div className={`h-full overflow-y-auto bg-muted/20 ${compact ? 'p-2' : 'p-4 sm:p-6'}`}>
            <div className="mx-auto flex h-full w-full max-w-sm flex-col overflow-hidden rounded-lg border border-border bg-[#efe7de] dark:bg-[#0b141a]">
                <div className="relative z-10 border-b border-black/10 bg-[#f0f2f5] px-3 py-2.5 dark:border-white/10 dark:bg-[#202c33]">
                    <div className="flex items-center gap-2.5">
                        <div className="flex size-9 items-center justify-center rounded-full bg-emerald-600 text-xl text-white">
                            {applicationName.substring(0, 1).toUpperCase()}
                        </div>
                        <div className="min-w-0 flex-1">
                            <p className="truncate text-sm font-semibold text-[#111b21] dark:text-[#e9edef]">{applicationName}</p>
                            <p className="text-[11px] text-[#667781] dark:text-[#8696a0]">Business Account</p>
                        </div>
                        {!compact && (
                            <div className="flex flex-row items-center gap-4">
                                <Video className="size-6 text-[#667781] dark:text-[#8696a0]" />
                                <Phone className="size-5 text-[#667781] dark:text-[#8696a0]" />
                                <MoreVertical className="size-5 text-[#667781] dark:text-[#8696a0]" />
                            </div>
                        )}
                    </div>
                </div>

                <div className="flex flex-1 flex-col px-3 py-3">
                    {!compact && (
                        <div className="mb-3 self-center rounded-md bg-white/80 px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-[#667781] dark:bg-[#182229] dark:text-[#8696a0]">
                            Today
                        </div>
                    )}

                    {showMedia && (
                        <div className="relative mb-2 max-w-[86%] rounded-2xl rounded-tl-sm bg-white p-1.5 shadow dark:bg-[#202c33]">
                            <img src={mediaUrl} alt="WhatsApp media" className="max-h-56 w-full rounded-xl object-cover" />
                            <div className="mt-1 text-right text-[10px] text-[#667781] dark:text-[#8696a0]">{timeString}</div>
                        </div>
                    )}

                    <div className="relative max-w-[86%] rounded-2xl rounded-tl-sm bg-white px-3 py-2 text-[14px] leading-5 text-[#111b21] shadow dark:bg-[#202c33] dark:text-[#e9edef]">
                        {hasHtml ? (
                            <div
                                className="[&_a]:text-emerald-600 [&_a]:underline [&_p]:my-0 [&_strong]:font-semibold"
                                dangerouslySetInnerHTML={{ __html: sanitizeInlinePreview(bubbleHtml) }}
                            />
                        ) : (
                            <p className="whitespace-pre-wrap">{bubbleHtml || 'No WhatsApp content rendered.'}</p>
                        )}
                        <div className="mt-1 text-right text-[10px] text-[#667781] dark:text-[#8696a0]">{timeString}</div>
                    </div>
                </div>

                {!compact && (
                    <div className="border-t border-black/10 bg-[#f0f2f5] p-2 dark:border-white/10 dark:bg-[#202c33]">
                        <div className="flex items-center gap-1.5">
                            <div className="flex flex-1 items-center gap-2 rounded-full bg-white px-3 py-2 text-[#667781] dark:bg-[#2a3942] dark:text-[#8696a0]">
                                <Smile className="h-4.5 w-4.5" />
                                <span className="flex-1 text-xs">Message</span>
                                <Paperclip className="h-4 w-4 -rotate-45" />
                                <Camera className="h-4 w-4" />
                            </div>
                            <div className="rounded-full bg-[#00a884] p-2 text-white">
                                <Mic className="h-4 w-4" />
                            </div>
                        </div>
                    </div>
                )}
            </div>
        </div>
    );
}

interface TemplateLibraryCardProps {
    template: Template;
    category: string;
    cloning: string | null;
    onOpenFullscreen: (template: Template) => void;
    onImport?: (name: string) => void;
}

function TemplateLibraryCard({ template, category, cloning, onOpenFullscreen, onImport }: TemplateLibraryCardProps) {
    const templateName = template.name.replace(/_/g, ' ').replace(/\b\w/g, (l) => l.toUpperCase());
    return <article aria-label={template.name} className="flex flex-col gap-3 border-b border-border py-4 last:border-0 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0 space-y-1">
            <div className="flex flex-wrap items-center gap-2">
                <h3 className="break-words text-sm font-semibold">{templateName}</h3>
                <Badge variant="outline">{channelMeta[template.channel]?.label || template.channel}</Badge>
                <Badge variant="outline" className="text-muted-foreground">{formatCategory(category)}</Badge>
                <span className="text-xs text-muted-foreground">{template.variables?.length || 0} fields</span>
            </div>
            <p className="line-clamp-2 text-sm text-muted-foreground">{template.description || 'Ready to import and adapt.'}</p>
            {typeof template.metadata?.usecase === 'string' && <p className="line-clamp-1 text-xs text-muted-foreground">{template.metadata.usecase}</p>}
        </div>
        <div className="grid grid-flow-col auto-cols-fr gap-2 sm:flex sm:shrink-0">
            <Button variant="outline" size="sm" className="min-h-11 lg:min-h-8" onClick={() => onOpenFullscreen(template)}>Preview</Button>
            {onImport && <Button size="sm" className="min-h-11 lg:min-h-8" disabled={cloning !== null} onClick={() => onImport(template.name)}>
                {cloning === template.name ? <><Loader2 className="size-4 animate-spin" />Importing…</> : 'Import'}
            </Button>}
        </div>
    </article>;
}

const CHANNELS = [
    { id: 'email', label: 'Email', icon: <Mail className="h-4 w-4" /> },
    { id: 'sms', label: 'SMS', icon: <MessageSquare className="h-4 w-4" /> },
    { id: 'whatsapp', label: 'WhatsApp', icon: <Phone className="h-4 w-4" /> },
    { id: 'push', label: 'Push', icon: <Bell className="h-4 w-4" /> },
    { id: 'webhook', label: 'Webhook', icon: <Webhook className="h-4 w-4" /> },
    { id: 'sse', label: 'SSE', icon: <Radio className="h-4 w-4" /> },
    { id: 'in_app', label: 'In-App', icon: <Globe className="h-4 w-4" /> },
];

export default function TemplateLibrary() {
    const { id: appId } = useParams<{ id: string }>();
    const navigate = useNavigate();
    const [searchParams] = useSearchParams();
    const environmentId = searchParams.get('environment') || 'default';
    const templatesHref = `/apps/${appId}?tab=templates${environmentId === 'default' ? '' : `&environment=${encodeURIComponent(environmentId)}`}`;
    const { setAppId: setNavAppId, setAppName: setNavAppName } = useAppNav();
    const [apiKey, setApiKey] = useState('');
    const [canWrite, setCanWrite] = useState(false);
    const [templates, setTemplates] = useState<Template[]>([]);
    const [loading, setLoading] = useState(true);
    const [loadError, setLoadError] = useState(false);
    const [loadAttempt, setLoadAttempt] = useState(0);
    const [search, setSearch] = useState('');
    const importInFlight = useRef(false);
    const [cloning, setCloning] = useState<string | null>(null);
    const [fullscreenTemplate, setFullscreenTemplate] = useState<Template | null>(null);
    const [renderedPreviews, setRenderedPreviews] = useState<Record<string, string>>({});
    const [previewLoading, setPreviewLoading] = useState<Record<string, boolean>>({});
    const previewRequestInFlightRef = useRef<Set<string>>(new Set());
    const previewRenderedRef = useRef<Set<string>>(new Set());

    const getTemplatePreviewKey = (t: Template) => t.id || t.name;

    const getPreviewStorageKey = (templateId: string) =>
        `frn:template-preview-data:${appId}:${templateId}`;

    useEffect(() => {
        previewRequestInFlightRef.current.clear();
        previewRenderedRef.current.clear();
        setRenderedPreviews({});
        setPreviewLoading({});
    }, [appId, apiKey]);

    const getDefaultRenderData = (t: Template): Record<string, string> => {
        if (t.id && appId) {
            try {
                const persisted = localStorage.getItem(getPreviewStorageKey(t.id));
                if (persisted) {
                    const parsed = JSON.parse(persisted) as Record<string, unknown>;
                    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
                        return Object.fromEntries(
                            Object.entries(parsed).map(([key, value]) => [key, value == null ? '' : String(value)]),
                        );
                    }
                }
            } catch {
                // Ignore invalid or inaccessible local storage.
            }
        }

        const sampleData = t.metadata?.sample_data as Record<string, unknown> | undefined;
        if (sampleData && typeof sampleData === 'object' && !Array.isArray(sampleData)) {
            return Object.fromEntries(
                Object.entries(sampleData).map(([key, value]) => [key, value == null ? '' : String(value)]),
            );
        }

        const generated: Record<string, string> = {};
        for (const variable of t.variables || []) {
            generated[variable] = variable;
        }
        return generated;
    };

    const renderTemplatePreview = async (t: Template) => {
        if (!apiKey || !canWrite) return;
        const key = getTemplatePreviewKey(t);

        if (previewRenderedRef.current.has(key) || previewRequestInFlightRef.current.has(key)) return;

        previewRequestInFlightRef.current.add(key);
        setPreviewLoading((prev) => ({ ...prev, [key]: true }));
        try {
            const payload = {
                data: getDefaultRenderData(t),
                editable: false,
            };
            const response = t.id
                ? await templatesAPI.render(apiKey, t.id, payload)
                : t.name
                    ? await templatesAPI.renderLibrary(apiKey, t.name, payload)
                    : null;
            previewRenderedRef.current.add(key);
            setRenderedPreviews((prev) => ({
                ...prev,
                [key]: response?.rendered_body || t.body,
            }));
        } catch {
            previewRenderedRef.current.add(key);
            setRenderedPreviews((prev) => ({ ...prev, [key]: t.body }));
        } finally {
            previewRequestInFlightRef.current.delete(key);
            setPreviewLoading((prev) => ({ ...prev, [key]: false }));
        }
    };

    useEffect(() => {
        if (!appId) return;
        let cancelled = false;
        setLoading(true);
        setLoadError(false);
        setCanWrite(false);
        setTemplates([]);
        (async () => {
            try {
                const app = await applicationsAPI.get(appId);
                if (cancelled) return;
                setCanWrite(app.role !== 'viewer');
                setNavAppId(appId);
                setNavAppName(app.app_name);
                localStorage.setItem('last_app_name', app.app_name);
                window.dispatchEvent(new CustomEvent('app-name-updated', { detail: app.app_name }));
                const key = environmentId === 'default' ? app.api_key || '' : `dashboard:${appId}:${environmentId}`;
                setApiKey(key);
                if (!key) throw new Error('Application access unavailable');
                const res = await templatesAPI.getLibrary(key);
                if (!cancelled) setTemplates(res.templates || []);
            } catch {
                if (!cancelled) setLoadError(true);
            } finally {
                if (!cancelled) setLoading(false);
            }
        })();
        return () => { cancelled = true; };
    }, [appId, environmentId, loadAttempt]);

    // Render only the selected template; browsing never renders the entire catalog.
    const openPreview = (template: Template) => {
        setFullscreenTemplate(template);
        void renderTemplatePreview(template);
    };

    const handleImport = async (name: string) => {
        if (!apiKey || !canWrite || importInFlight.current) return;
        importInFlight.current = true;
        setCloning(name);
        try {
            await templatesAPI.cloneFromLibrary(apiKey, name);
            expireApiQueryCache(`templates-${appId}-`);
            toast.success(`Template "${name}" imported successfully!`);
            navigate(templatesHref);
        } catch (error: any) {
            const msg = error?.response?.data?.message || error?.message || 'Import failed';
            toast.error(msg);
        } finally {
            importInFlight.current = false;
            setCloning(null);
        }
    };

    const getCategory = (t: Template) =>
        (t.metadata?.category as string) || 'notification';

    const [activeChannel, setActiveChannel] = useState<string>('all');

    const channelsWithCounts = useMemo(
        () =>
            [{ id: 'all', label: 'All', icon: null }, ...CHANNELS].map((ch) => ({
                ...ch,
                count: ch.id === 'all' ? templates.length : templates.filter((t) => t.channel === ch.id).length,
            })).filter((ch) => ch.count > 0),
        [templates],
    );

    useEffect(() => {
        if (channelsWithCounts.length === 0) return;
        if (!channelsWithCounts.some((ch) => ch.id === activeChannel)) {
            setActiveChannel(channelsWithCounts[0].id);
        }
    }, [channelsWithCounts, activeChannel]);

    const filteredTemplates = useMemo(() => {
        const orderWeight: Record<string, number> = {
            'welcome_email': 100,
            'password_reset': 100,
            'order_confirmation': 100,
            'appointment_reminder': 100,
            'booking_confirmation': 100,
            'maintenance_notice': 100,
        };
        const query = search.trim().toLowerCase().replace(/_/g, ' ');
        const list = templates.filter((t) => (activeChannel === 'all' || t.channel === activeChannel) && [t.name, t.description, t.metadata?.usecase, t.metadata?.category].filter(value => typeof value === 'string').some(value => String(value).toLowerCase().replace(/_/g, ' ').includes(query)));
        return list.sort((a, b) => {
            const weightA = orderWeight[a.name] || 0;
            const weightB = orderWeight[b.name] || 0;
            return weightA - weightB;
        });
    }, [templates, activeChannel, search]);

    const defaultRenderDataByTemplate = useMemo(() => {
        const result: Record<string, Record<string, string>> = {};
        for (const t of templates) {
            result[getTemplatePreviewKey(t)] = getDefaultRenderData(t);
        }
        return result;
    }, [templates, appId]);

    const fullscreenPreviewKey = fullscreenTemplate ? getTemplatePreviewKey(fullscreenTemplate) : null;
    const fullscreenPreviewLoading = fullscreenPreviewKey ? !!previewLoading[fullscreenPreviewKey] : false;
    const fullscreenDefaultRenderData = fullscreenPreviewKey ? defaultRenderDataByTemplate[fullscreenPreviewKey] || {} : {};
    const fullscreenRenderedPreview = fullscreenPreviewKey
        ? renderedPreviews[fullscreenPreviewKey] || applyDefaultsToTemplateBody(fullscreenTemplate?.body || '', fullscreenDefaultRenderData)
        : '';

    return (
        <>
            <Card>
                <CardHeader>
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div><CardTitle>Template Library</CardTitle><p className="mt-1 text-sm text-muted-foreground">{canWrite ? 'Choose a template to preview or import.' : 'Choose a template to preview.'}</p></div>
                        <Button variant="outline" size="sm" className="max-lg:min-h-11 max-sm:w-full" onClick={() => navigate(templatesHref)}><ArrowLeft className="size-4" />Back to Templates</Button>
                    </div>
                </CardHeader>
                <CardContent className="space-y-3">
                    <label className="block space-y-1 text-sm">
                        <span>Search library</span>
                        <Input type="search" value={search} onChange={event => setSearch(event.target.value)} placeholder="Name, description, category" className="min-h-11" />
                    </label>
                    <Tabs value={activeChannel} onValueChange={setActiveChannel}>
                        <TabsList aria-label="Library channels" variant="line" className="group-data-horizontal/tabs:h-auto grid w-full grid-cols-2 gap-x-1 gap-y-2 min-[460px]:grid-cols-3 sm:flex sm:flex-wrap sm:justify-start">
                            {channelsWithCounts.map(ch => <TabsTrigger key={ch.id} value={ch.id} className="min-h-11 h-auto gap-1.5 px-1 max-sm:[&_svg]:hidden sm:flex-none sm:px-2">
                                {ch.icon}{ch.label}<Badge variant="outline" className="px-1 text-xs">{ch.count}</Badge>
                            </TabsTrigger>)}
                        </TabsList>
                    </Tabs>
                    {loading ? <div aria-label="Loading library" className="space-y-3">{Array.from({ length: 4 }, (_, i) => <Skeleton key={i} className="h-16 w-full" />)}</div>
                        : loadError ? <div role="alert" className="flex flex-wrap items-center gap-3 py-6">Could not load the template library.<Button variant="outline" size="sm" className="max-lg:min-h-11" onClick={() => setLoadAttempt(value => value + 1)}>Retry</Button></div>
                        : <section aria-label="Library templates">
                            <p className="text-xs text-muted-foreground" aria-live="polite">{filteredTemplates.length} {filteredTemplates.length === 1 ? 'template' : 'templates'}</p>
                            {filteredTemplates.length === 0 ? <p className="py-8 text-sm text-muted-foreground">No templates match your search and channel.</p> : filteredTemplates.map(t => <TemplateLibraryCard key={t.name} template={t} category={getCategory(t)} cloning={cloning} onOpenFullscreen={openPreview} onImport={canWrite ? handleImport : undefined} />)}
                        </section>}
                </CardContent>
            </Card>

            <SlidePanel
                open={!!fullscreenTemplate}
                onClose={() => setFullscreenTemplate(null)}
                title={fullscreenTemplate ? `Preview: ${fullscreenTemplate.name}` : 'Preview'}
                size="full"
            >
                {fullscreenTemplate && (
                    <div className="flex h-full flex-col gap-3">
                        <div className="flex flex-wrap items-center gap-2 rounded-md border border-border/70 bg-muted/20 px-3 py-2 text-xs text-muted-foreground">
                            <span>Rendered with default sample values.</span>
                            <Badge variant="outline" className="text-[10px]">
                                {channelMeta[fullscreenTemplate.channel]?.label || fullscreenTemplate.channel}
                            </Badge>
                            {fullscreenTemplate.channel === 'email' && fullscreenTemplate.subject && (
                                <p className="w-full min-w-0 font-medium leading-relaxed [overflow-wrap:anywhere]">
                                    Subject: {applyDefaultsToTemplateBody(fullscreenTemplate.subject, fullscreenDefaultRenderData)}
                                </p>
                            )}
                        </div>

                        <div className="min-h-0 flex-1 rounded-md border border-border/80 bg-background p-3">
                            {fullscreenPreviewLoading ? (
                                <div className="flex h-full items-center justify-center text-muted-foreground">
                                    <Loader2 className="h-5 w-5 animate-spin" />
                                </div>
                            ) : fullscreenTemplate.channel === 'email' ? (
                                <EmailPreviewViewport
                                    html={fullscreenRenderedPreview}
                                    title={`Fullscreen Preview: ${fullscreenTemplate.name}`}
                                    sandbox=""
                                />
                            ) : fullscreenTemplate.channel === 'whatsapp' ? (
                                <WhatsAppMobilePreview
                                    rendered={fullscreenRenderedPreview}
                                    mediaUrl={getWhatsAppMediaUrlFromDefaults(fullscreenDefaultRenderData) || getWhatsAppMediaUrl(fullscreenTemplate)}
                                />
                            ) : (
                                <div className="h-full overflow-auto rounded-md border border-border bg-muted/15 p-4">
                                    <pre className="text-sm font-mono whitespace-pre-wrap wrap-break-word text-foreground">
                                        {fullscreenRenderedPreview}
                                    </pre>
                                </div>
                            )}
                        </div>
                    </div>
                )}
            </SlidePanel>
        </>
    );
}
