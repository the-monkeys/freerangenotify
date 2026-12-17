import { automationMenuClass } from '../../lib/automation-select';
import React, { useState, useCallback, useEffect } from 'react';
import { environmentsAPI } from '../../services/api';
import type { Environment, EnvironmentName } from '../../types';
import { useApiQuery } from '../../hooks/use-api-query';
import { extractErrorMessage } from '../../lib/utils';
import { Button } from '../ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../ui/card';
import { Label } from '../ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select';
import { Badge } from '../ui/badge';
import { Checkbox } from '../ui/checkbox';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../ui/dialog';
import { SlidePanel } from '../ui/slide-panel';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import SkeletonTable from '../SkeletonTable';
import { toast } from 'sonner';
import { Loader2, Globe, Plus, Key, Copy, Check, ArrowRight, Trash2, Eye, EyeOff } from 'lucide-react';

interface AppEnvironmentsProps {
    appId: string;
    isOwner: boolean;
    currentApiKey: string;
    currentEnvironmentId?: string;
    onApiKeyChange: (apiKey: string, envName: string,envId:string) => void;
}

const ENV_NAMES: EnvironmentName[] = ['development', 'staging', 'production'];

const ENV_COLORS: Record<string, string> = {
    development: 'bg-blue-100 text-blue-800 border-blue-300',
    staging: 'bg-amber-100 text-amber-800 border-amber-300',
    production: 'bg-green-100 text-green-800 border-green-300',
};

const PROMOTE_RESOURCES = [
    { key: 'templates', label: 'Templates' },
    { key: 'workflows', label: 'Workflows' },
];

const AppEnvironments: React.FC<AppEnvironmentsProps> = ({ appId, isOwner, currentApiKey, currentEnvironmentId, onApiKeyChange }) => {
    const [createOpen, setCreateOpen] = useState(false);
    const [newEnvName, setNewEnvName] = useState<EnvironmentName>('development');
    const [creating, setCreating] = useState(false);
    const [apiKeyDialog, setApiKeyDialog] = useState<{ key: string; name: string } | null>(null);
    const [copied, setCopied] = useState(false);
    const [removeConfirm, setRemoveConfirm] = useState<Environment | null>(null);
    const [removeLoading, setRemoveLoading] = useState(false);
    const [promoteOpen, setPromoteOpen] = useState(false);
    const [promoteSource, setPromoteSource] = useState('');
    const [promoteTarget, setPromoteTarget] = useState('');
    const [promoteResources, setPromoteResources] = useState<string[]>(['templates']);
    const [promoting, setPromoting] = useState(false);
    const [revealedKeys, setRevealedKeys] = useState<Record<string, string>>({});
    useEffect(() => { setRevealedKeys({}); setApiKeyDialog(null); }, [appId]);

    const fetcher = useCallback(() => environmentsAPI.list(appId), [appId]);
    const { data: environments, loading, refetch } = useApiQuery<Environment[]>(fetcher, [appId], { cacheKey: `app-environments-${appId}` });

    const existingNames = (environments || []).map(e => e.name);
    const availableNames = ENV_NAMES.filter(n => !existingNames.includes(n));
    const selectedNewEnvName = availableNames.includes(newEnvName) ? newEnvName : availableNames[0];

    const switchToDefault = () => onApiKeyChange('', 'Default', 'default');

    const handleCreate = async () => {
        if (!isOwner || !selectedNewEnvName) return;
        setCreating(true);
        try {
            const result = await environmentsAPI.create(appId, { name: selectedNewEnvName });
            toast.success(`Environment "${selectedNewEnvName}" created`);
            setCreateOpen(false);
            refetch();
            if (result?.api_key) {
                setApiKeyDialog({ key: result.api_key, name: selectedNewEnvName });
            }
        } catch (err: any) {
            toast.error(extractErrorMessage(err, 'Failed to create environment'));
        } finally {
            setCreating(false);
        }
    };

    const handleRemove = async () => {
        if (!isOwner || !removeConfirm) return;
        setRemoveLoading(true);
        try {
            await environmentsAPI.delete(appId, removeConfirm.id);
            toast.success(`Deleted environment "${removeConfirm.name}"`);
            setRemoveConfirm(null);
            if (removeConfirm.id === currentEnvironmentId) switchToDefault();
            refetch();
        } catch (err: any) {
            toast.error(extractErrorMessage(err, 'Failed to delete environment'));
        } finally {
            setRemoveLoading(false);
        }
    };

    const validPair = promoteSource !== promoteTarget &&
        !!environments?.some(env => env.id === promoteSource) &&
        !!environments?.some(env => env.id === promoteTarget);

    const handlePromote = async () => {
        if (!isOwner) return;
        if (!validPair || promoteResources.length === 0) {
            toast.error('Select source, target, and at least one resource');
            return;
        }
        setPromoting(true);
        try {
            await environmentsAPI.promote(appId, {
                source_env_id: promoteSource,
                target_env_id: promoteTarget,
                resources: promoteResources,
            });
            toast.success('Resources promoted successfully');
            setPromoteOpen(false);
            setPromoteSource('');
            setPromoteTarget('');
            setPromoteResources(['templates']);
            refetch();
        } catch (err: any) {
            toast.error(extractErrorMessage(err, 'Promotion failed'));
        } finally {
            setPromoting(false);
        }
    };

    const toggleResource = (key: string) => {
        setPromoteResources(prev =>
            prev.includes(key) ? prev.filter(r => r !== key) : [...prev, key]
        );
    };

    const copyToClipboard = (text: string) => {
        navigator.clipboard.writeText(text);
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    return (
        <Card>
            <CardHeader>
                <div className="flex flex-wrap justify-between items-center gap-3">
                    <CardTitle className="flex items-center gap-2">
                        <Globe className="h-5 w-5" />
                        Environments
                    </CardTitle>
                    <div className="flex flex-wrap gap-2">
                        {currentEnvironmentId && currentEnvironmentId !== 'default' && (
                            <Button variant="outline" size="sm" className="min-h-11" onClick={switchToDefault}>
                                Switch to Default
                            </Button>
                        )}
                        {isOwner && (environments || []).length >= 2 && (
                            <Button variant="outline" size="sm" className="min-h-11" onClick={() => setPromoteOpen(true)}>
                                <ArrowRight className="h-4 w-4 mr-2" />
                                Promote
                            </Button>
                        )}
                        {isOwner && availableNames.length > 0 && (
                            <Button size="sm" className="min-h-11" onClick={() => setCreateOpen(true)}>
                                <Plus className="h-4 w-4 mr-2" />
                                Add Environment
                            </Button>
                        )}
                    </div>
                </div>
            </CardHeader>
            <CardContent>
                {loading ? (
                    <SkeletonTable columns={4} />
                ) : !environments || environments.length === 0 ? (
                    <EmptyState
                        title="No environments"
                        description={isOwner ? "Create environments to separate development, staging, and production configurations." : "The application owner can add environments."}
                        action={isOwner && availableNames.length > 0 ? { label: 'Add Environment', onClick: () => setCreateOpen(true) } : undefined}
                    />
                ) : (
                    <div className="space-y-3">
                        {environments.map(env => {
                            const selected = currentEnvironmentId ? env.id === currentEnvironmentId : env.api_key === currentApiKey;
                            return (
                            <div
                                key={env.id}
                                className={`border rounded-lg p-4 transition-colors ${selected ? 'border-foreground bg-muted/50' : 'border-border'}`}
                            >
                                <div className="flex flex-wrap items-center justify-between gap-2 mb-2">
                                    <div className="flex items-center gap-2">
                                        <Badge variant="outline" className={ENV_COLORS[env.name] || ''}>
                                            {env.name}
                                        </Badge>
                                        {env.is_default && (
                                            <Badge variant="secondary" className="text-xs">default</Badge>
                                        )}
                                        {selected && (
                                            <Badge className="text-xs bg-foreground text-background">active</Badge>
                                        )}
                                    </div>
                                    <div className="flex items-center gap-1">
                                        {!selected && (
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                className="min-h-11 text-xs" aria-label={`Switch to ${env.name}`}
                                                onClick={() => onApiKeyChange(env.api_key, env.name,env.id)}
                                            >
                                                Switch to this
                                            </Button>
                                        )}
                                        {isOwner && !env.is_default && (
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                className="min-h-11 min-w-11 text-destructive hover:text-destructive"
                                                onClick={() => setRemoveConfirm(env)}
                                                aria-label={`Delete environment ${env.name}`}
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </Button>
                                        )}
                                    </div>
                                </div>
                                {isOwner && (
                                    <div className="flex items-center gap-2 text-xs">
                                        <Key className="h-3.5 w-3.5 text-muted-foreground" />
                                        <code className="min-w-0 break-all font-mono text-muted-foreground select-all">
                                            {revealedKeys[env.id] || "Stored securely — owner access required"}
                                        </code>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            className="h-11 w-11 shrink-0 p-0"
                                            onClick={async () => { if(revealedKeys[env.id]) {setRevealedKeys(prev=>({...prev,[env.id]:""}));return;} try{const key=await environmentsAPI.revealKey(appId,env.id);setRevealedKeys(prev=>({...prev,[env.id]:key}));}catch{toast.error("Only the application owner can reveal this key");} }}
                                            aria-label={revealedKeys[env.id] ? 'Hide API key' : 'Reveal API key'}
                                        >
                                            {revealedKeys[env.id] ? <EyeOff className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
                                        </Button>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            className="h-11 w-11 shrink-0 p-0"
                                            onClick={async () => {try{copyToClipboard(revealedKeys[env.id] || await environmentsAPI.revealKey(appId,env.id));}catch{toast.error("Only the application owner can copy this key");}}}
                                            aria-label="Copy API key"
                                        >
                                            <Copy className="h-3.5 w-3.5" />
                                        </Button>
                                    </div>
                                )}
                                <p className="text-xs text-muted-foreground mt-1">
                                    Created {env.created_at ? new Date(env.created_at).toLocaleDateString() : '—'}
                                </p>
                            </div>
                        );})}
                    </div>
                )}
            </CardContent>

            {isOwner && <>
                {/* Create Environment Panel */}
                <SlidePanel
                    open={createOpen}
                    onClose={() => setCreateOpen(false)}
                    title="Add Environment"
                >
                    <div className="space-y-4 p-1">
                        <div className="space-y-1.5">
                            <Label htmlFor="new-environment-name" className="text-xs">Environment Name</Label>
                            <Select value={selectedNewEnvName || ''} onValueChange={v => setNewEnvName(v as EnvironmentName)}>
                                <SelectTrigger id="new-environment-name" className="w-full min-h-11">
                                    <SelectValue placeholder="Select an environment" />
                                </SelectTrigger>
                                <SelectContent position="popper" align="start" collisionPadding={12} className={automationMenuClass}>
                                    {availableNames.map(n => (
                                        <SelectItem key={n} value={n}>{n}</SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </div>
                        <Button onClick={handleCreate} className="w-full min-h-11" disabled={creating || !selectedNewEnvName}>
                            {creating ? <Loader2 className="h-4 w-4 animate-spin mr-2" /> : null}
                            Create Environment
                        </Button>
                    </div>
                </SlidePanel>

                {/* Promote Panel */}
                <SlidePanel
                    open={promoteOpen}
                    onClose={() => setPromoteOpen(false)}
                    title="Promote Resources"
                >
                    <div className="space-y-4 p-1">
                        <p className="text-sm text-muted-foreground">
                            Copy resources to another environment. Matching templates in the target may be updated. Choose a target without conflicting workflow triggers.
                        </p>
                        <div className="space-y-1.5">
                            <Label className="text-xs" htmlFor="promotion-source">Source</Label>
                            <Select value={promoteSource} onValueChange={value => {
                                setPromoteSource(value);
                                if (value === promoteTarget) setPromoteTarget('');
                            }}>
                                <SelectTrigger id="promotion-source" className="w-full min-h-11">
                                    <SelectValue placeholder="Select source…" />
                                </SelectTrigger>
                                <SelectContent position="popper" align="start" collisionPadding={12} className={automationMenuClass}>
                                    {(environments || []).map(e => (
                                        <SelectItem className="min-h-11" key={e.id} value={e.id}>{e.name}</SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </div>
                        <div className="space-y-1.5">
                            <Label className="text-xs" htmlFor="promotion-target">Target</Label>
                            <Select value={promoteTarget} onValueChange={setPromoteTarget}>
                                <SelectTrigger id="promotion-target" className="w-full min-h-11">
                                    <SelectValue placeholder="Select target…" />
                                </SelectTrigger>
                                <SelectContent position="popper" align="start" collisionPadding={12} className={automationMenuClass}>
                                    {(environments || []).filter(e => e.id !== promoteSource).map(e => (
                                        <SelectItem className="min-h-11" key={e.id} value={e.id}>{e.name}</SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </div>
                        <div className="space-y-2">
                            <Label className="text-xs">Resources to Promote</Label>
                            {PROMOTE_RESOURCES.map(r => (
                                <label key={r.key} className="flex min-h-11 cursor-pointer items-center gap-2">
                                    <Checkbox
                                        aria-label={r.label}
                                        checked={promoteResources.includes(r.key)}
                                        onCheckedChange={() => toggleResource(r.key)}
                                    />
                                    <span className="text-sm">{r.label}</span>
                                </label>
                            ))}
                        </div>
                        <Button
                            onClick={handlePromote}
                            className="w-full min-h-11"
                            disabled={promoting || !validPair || promoteResources.length === 0}
                        >
                            {promoting ? <Loader2 className="h-4 w-4 animate-spin mr-2" /> : null}
                            Promote
                        </Button>
                    </div>
                </SlidePanel>

                {/* API Key Created Dialog */}
                <Dialog open={!!apiKeyDialog} onOpenChange={open => { if (!open) setApiKeyDialog(null); }}>
                    <DialogContent>
                        <DialogHeader>
                            <DialogTitle>Environment API Key</DialogTitle>
                        </DialogHeader>
                        <div className="space-y-3">
                            <p className="text-sm text-muted-foreground">
                                API key for <strong>{apiKeyDialog?.name}</strong>. Save it securely — it will not be shown again at full length.
                            </p>
                            <div className="flex items-center gap-2">
                                <code className="flex-1 bg-muted px-3 py-2 rounded border border-border text-xs font-mono break-all select-all">
                                    {apiKeyDialog?.key}
                                </code>
                                <Button
                                    variant="outline"
                                    size="sm"
                                    onClick={() => apiKeyDialog && copyToClipboard(apiKeyDialog.key)}
                                    aria-label="Copy API key"
                                >
                                    {copied ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
                                </Button>
                            </div>
                        </div>
                    </DialogContent>
                </Dialog>

                {/* Remove Confirmation */}
                <ConfirmDialog
                    open={!!removeConfirm}
                    onOpenChange={open => { if (!open) setRemoveConfirm(null); }}
                    title="Delete Environment"
                    description={removeConfirm ? `Delete the "${removeConfirm.name}" environment? All data within it will be lost.` : ''}
                    confirmLabel="Delete"
                    variant="destructive"
                    loading={removeLoading}
                    onConfirm={handleRemove}
                />
            </>}
        </Card>
    );
};

export default AppEnvironments;
