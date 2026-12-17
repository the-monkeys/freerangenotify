import React, { useEffect, useId, useState } from 'react';
import { applicationsAPI } from '../../services/api';
import { useAuth } from '../../contexts/AuthContext';
import type { Application } from '../../types';
import { useApiQuery } from '../../hooks/use-api-query';
import { extractErrorMessage } from '../../lib/utils';
import { Button } from '../ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../ui/card';
import { Checkbox } from '../ui/checkbox';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select';
import { Badge } from '../ui/badge';
import ConfirmDeleteDialog from '../ConfirmDeleteDialog';
import { toast } from 'sonner';
import { Link2, Unlink, Loader2, Trash2, ShieldAlert } from 'lucide-react';

const RESOURCE_TYPES = [
    { id: 'users', label: 'Users', description: 'Subscriber users and their preferences' },
    { id: 'templates', label: 'Templates', description: 'Notification templates across all channels' },
    { id: 'workflows', label: 'Workflows', description: 'Automation workflows and triggers' },
    { id: 'digest_rules', label: 'Digest Rules', description: 'Notification batching/digest configurations' },
    { id: 'topics', label: 'Topics', description: 'Topic subscriptions and subscriber groups' },
    { id: 'providers', label: 'Providers', description: 'Custom notification provider configurations' },
];

interface AppImportProps {
    appId: string;
    appName: string;
}

interface LinkRecord {
    link_id: string;
    source_app_id: string;
    resource_type: string;
    resource_id: string;
    linked_at: string;
}

const AppImport: React.FC<AppImportProps> = ({ appId, appName }) => {
    const { user } = useAuth();
    const sourceFieldId = useId();
    const ownerId = user?.user_id;
    const { data: listedApps, loading: loadingApps, error: appsError, refetch: loadApps } = useApiQuery(
        () => applicationsAPI.list(),
        [ownerId],
        { enabled: !!ownerId }
    );
    const apps = (listedApps ?? []).filter((app: Application) =>
        app.app_id !== appId && app.admin_user_id === ownerId
    );
    const [sourceAppId, setSourceAppId] = useState('');
    const [selectedTypes, setSelectedTypes] = useState<string[]>([]);
    const [importing, setImporting] = useState(false);
    const [links, setLinks] = useState<LinkRecord[]>([]);
    const [loadingLinks, setLoadingLinks] = useState(true);
    const [removeAllOpen, setRemoveAllOpen] = useState(false);
    const [removeAllLoading, setRemoveAllLoading] = useState(false);
    const [linksError, setLinksError] = useState(false);
    const canManageLinks = !loadingLinks && !linksError && !importing && !removeAllLoading;

    useEffect(() => {
        loadLinks();
    }, [appId]);

    const loadLinks = async () => {
        setLoadingLinks(true);
        setLinksError(false);
        try {
            const result = await applicationsAPI.listLinks(appId);
            const rows = result.links === null && result.total_count === 0 ? [] : result.links;
            if (!Array.isArray(rows) || (result.total_count != null && result.total_count !== rows.length)) {
                throw new Error('Incomplete link list');
            }
            setLinks(rows);
        } catch {
            setLinks([]);
            setLinksError(true);
        } finally {
            setLoadingLinks(false);
        }
    };

    const toggleType = (id: string) => {
        setSelectedTypes(prev =>
            prev.includes(id) ? prev.filter(t => t !== id) : [...prev, id]
        );
    };

    const handleImport = async () => {
        if (!sourceApp || selectedTypes.length === 0) {
            toast.error('Select a source app and at least one resource type');
            return;
        }
        setImporting(true);
        try {
            const result = await applicationsAPI.importResources(appId, sourceAppId, selectedTypes);
            const linkedTotal = Object.values(result.linked).reduce((a, b) => a + b, 0);
            const skippedTotal = Object.values(result.skipped).reduce((a, b) => a + b, 0);
            toast.success(`Linked ${linkedTotal} resource(s)${skippedTotal > 0 ? `, ${skippedTotal} already linked` : ''}`);
            setSelectedTypes([]);
        } catch (err) {
            toast.error(extractErrorMessage(err, 'Could not confirm the import. Check active links before retrying.'));
        } finally {
            // Some links can persist even if the bulk write or its response fails.
            await loadLinks();
            setImporting(false);
        }
    };

    const handleUnlink = async (linkId: string) => {
        try {
            await applicationsAPI.removeLink(appId, linkId);
            setLinks(prev => prev.filter(l => l.link_id !== linkId));
            toast.success('Link removed');
        } catch (err) {
            toast.error(extractErrorMessage(err, 'Failed to remove link'));
        }
    };

    const handleUnlinkAll = () => {
        setRemoveAllOpen(true);
    };

    const handleConfirmUnlinkAll = async () => {
        setRemoveAllLoading(true);
        try {
            await applicationsAPI.removeAllLinks(appId);
            setLinks([]);
            toast.success('All links removed');
            setRemoveAllOpen(false);
        } catch (err) {
            toast.error(extractErrorMessage(err, 'Failed to remove links'));
        } finally {
            setRemoveAllLoading(false);
        }
    };

    const sourceApp = apps.find(a => a.app_id === sourceAppId);

    const linksBySource = links.reduce<Record<string, LinkRecord[]>>((acc, l) => {
        (acc[l.source_app_id] = acc[l.source_app_id] || []).push(l);
        return acc;
    }, {});

    const linksByType = links.reduce<Record<string, number>>((acc, l) => {
        acc[l.resource_type] = (acc[l.resource_type] || 0) + 1;
        return acc;
    }, {});

    return (
        <div className="space-y-6">
            {/* Import Section */}
            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                        <Link2 className="h-5 w-5" />
                        Import Resources from Another App
                    </CardTitle>
                    <p className="text-sm text-muted-foreground mt-1">
                        Link resources from a source app into <strong>{appName}</strong>. Linked resources appear as read-only — no data is duplicated.
                    </p>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="flex items-start gap-2 p-3 rounded-lg bg-muted/50 text-sm text-muted-foreground">
                        <ShieldAlert className="h-4 w-4 mt-0.5 shrink-0" />
                        <span>Only applications you own are shown below. You must have admin or owner access on both the source and target app to import resources.</span>
                    </div>

                    {/* Source App Selector */}
                    <div>
                        <label htmlFor={sourceFieldId} className="text-sm font-medium mb-1.5 block">Source Application</label>
                        {loadingApps ? (
                            <p role="status" className="text-sm text-muted-foreground">Loading source applications…</p>
                        ) : appsError ? (
                            <div role="alert" className="space-y-2 text-sm text-muted-foreground">
                                <p>Could not load source applications.</p>
                                <Button type="button" variant="outline" size="sm" className="min-h-11" onClick={() => void loadApps()}>Retry source applications</Button>
                            </div>
                        ) : apps.length === 0 ? (
                            <p className="text-sm text-muted-foreground">No other apps found. Create another app first to link resources.</p>
                        ) : (
                            <Select value={sourceAppId} onValueChange={setSourceAppId}>
                                <SelectTrigger id={sourceFieldId} className="min-h-11 w-full max-w-md">
                                    <SelectValue placeholder="Select an app to import from..." />
                                </SelectTrigger>
                                <SelectContent>
                                    {apps.map(a => (
                                        <SelectItem key={a.app_id} value={a.app_id}>{a.app_name}</SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        )}
                    </div>

                    {/* Resource Type Checkboxes */}
                    {sourceApp && !loadingApps && !appsError && (
                        <div>
                            <label className="text-sm font-medium mb-2 block">Resource Types to Link</label>
                            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
                                {RESOURCE_TYPES.map(rt => (
                                    <label
                                        key={rt.id}
                                        className={`flex items-start gap-3 p-3 rounded-lg border cursor-pointer transition-colors ${selectedTypes.includes(rt.id) ? 'border-primary bg-primary/5' : 'border-border hover:border-muted-foreground/30'}`}
                                    >
                                        <Checkbox
                                            checked={selectedTypes.includes(rt.id)}
                                            onCheckedChange={() => toggleType(rt.id)}
                                            className="mt-0.5"
                                        />
                                        <div>
                                            <div className="font-medium text-sm">{rt.label}</div>
                                            <div className="text-xs text-muted-foreground">{rt.description}</div>
                                        </div>
                                    </label>
                                ))}
                            </div>
                        </div>
                    )}

                    {/* Import Button */}
                    {sourceApp && !loadingApps && !appsError && selectedTypes.length > 0 && (
                        <div className="flex items-center gap-3 pt-2">
                            <Button onClick={handleImport} disabled={!canManageLinks} className="min-h-11 h-auto max-w-full whitespace-normal text-left">
                                {importing ? (
                                    <><Loader2 className="h-4 w-4 animate-spin mr-2" /> Linking...</>
                                ) : (
                                    <span className="min-w-0 break-words">
                                        Link from <strong>{sourceApp.app_name}</strong> to <strong>{appName}</strong>
                                        {' '}({selectedTypes.length} type{selectedTypes.length > 1 ? 's' : ''})
                                    </span>
                                )}
                            </Button>
                        </div>
                    )}
                </CardContent>
            </Card>

            {/* Active Links Section */}
            <Card>
                <CardHeader className="flex flex-row items-center justify-between">
                    <div>
                        <CardTitle className="flex items-center gap-2">
                            Active Links
                            {canManageLinks && links.length > 0 && <Badge variant="secondary">{links.length}</Badge>}
                        </CardTitle>
                        <p className="text-sm text-muted-foreground mt-1">
                            Resources currently linked into this app from other apps.
                        </p>
                    </div>
                    {canManageLinks && links.length > 0 && (
                        <Button variant="outline" size="sm" onClick={handleUnlinkAll} className="min-h-11 text-destructive hover:text-destructive">
                            <Trash2 className="h-3.5 w-3.5 mr-1" /> Remove All
                        </Button>
                    )}
                </CardHeader>
                <CardContent>
                    {loadingLinks ? (
                        <div className="flex items-center gap-2 text-muted-foreground py-4">
                            <Loader2 className="h-4 w-4 animate-spin" /> Loading links...
                        </div>
                    ) : linksError ? (
                        <div role="alert" className="space-y-2 py-4 text-sm">
                            <p>Could not load all linked resources. Check the list before making changes.</p>
                            <Button type="button" variant="outline" className="min-h-11" onClick={() => void loadLinks()}>
                                Retry linked resources
                            </Button>
                        </div>
                    ) : links.length === 0 ? (
                        <p className="text-muted-foreground py-4">No linked resources yet. Use the import section above to link resources from another app.</p>
                    ) : (
                        <div className="space-y-4">
                            {/* Summary badges */}
                            <div className="flex flex-wrap gap-2">
                                {Object.entries(linksByType).map(([type, count]) => (
                                    <Badge key={type} variant="outline" className="text-xs">
                                        {type}: {count}
                                    </Badge>
                                ))}
                            </div>

                            {/* Links grouped by source app */}
                            {Object.entries(linksBySource).map(([srcAppId, srcLinks]) => {
                                const srcApp = apps.find(a => a.app_id === srcAppId);
                                const typeCount = srcLinks.reduce<Record<string, number>>((acc, l) => {
                                    acc[l.resource_type] = (acc[l.resource_type] || 0) + 1;
                                    return acc;
                                }, {});

                                return (
                                    <div key={srcAppId} className="border rounded-lg p-4">
                                        <div className="flex items-center justify-between mb-2">
                                            <div className="font-medium flex items-center gap-2">
                                                From: <span className="text-primary">{srcApp?.app_name || srcAppId.slice(0, 8) + '...'}</span>
                                                {!srcApp && <Badge variant="destructive" className="text-[10px]">orphaned</Badge>}
                                            </div>
                                            <span className="text-xs text-muted-foreground">{srcLinks.length} link(s)</span>
                                        </div>
                                        <div className="flex flex-wrap gap-2 mb-3">
                                            {Object.entries(typeCount).map(([type, count]) => (
                                                <Badge key={type} variant="secondary" className="text-xs">
                                                    {type} ({count})
                                                </Badge>
                                            ))}
                                        </div>
                                        <details className="text-sm">
                                            <summary className="min-h-11 py-3 cursor-pointer text-muted-foreground hover:text-foreground">
                                                Show individual links
                                            </summary>
                                            <div className="mt-2 max-h-48 overflow-y-auto space-y-1">
                                                {srcLinks.map(link => (
                                                    <div key={link.link_id} className="flex flex-wrap items-center justify-between gap-x-2 rounded px-2 py-1 hover:bg-muted/50">
                                                        <div className="flex min-w-0 flex-wrap items-center gap-2 text-xs">
                                                            <Badge variant="outline" className="text-[10px]">{link.resource_type}</Badge>
                                                            <span className="font-mono text-muted-foreground">{link.resource_id.slice(0, 12)}...</span>
                                                        </div>
                                                        <Button
                                                            variant="ghost"
                                                            size="icon"
                                                            className="h-11 w-11 shrink-0 p-0 text-muted-foreground hover:text-destructive"
                                                            aria-label={`Remove ${link.resource_type.replace(/_/g, ' ')} link for ${link.resource_id.slice(0, 12)}`}
                                                            disabled={!canManageLinks}
                                                            onClick={() => handleUnlink(link.link_id)}
                                                        >
                                                            <Unlink className="h-3 w-3" />
                                                        </Button>
                                                    </div>
                                                ))}
                                            </div>
                                        </details>
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </CardContent>
            </Card>

            <ConfirmDeleteDialog
                open={removeAllOpen}
                onOpenChange={setRemoveAllOpen}
                title="Remove All Resource Links"
                description="Remove all resource links? Resources in the source app are not affected."
                confirmLabel="Remove All"
                confirmVariant="destructive"
                loading={removeAllLoading}
                onConfirm={handleConfirmUnlinkAll}
            />
        </div>
    );
};

export default AppImport;
