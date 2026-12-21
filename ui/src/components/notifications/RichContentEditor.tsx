import React from 'react';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../ui/tabs';
import { Button } from '../ui/button';
import { Input } from '../ui/input';
import { Label } from '../ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select';
import { Checkbox } from '../ui/checkbox';
import { Badge } from '../ui/badge';
import { Plus, X, Upload, Loader2 } from 'lucide-react';
import type {
    ContentAttachment,
    ContentAction,
    ContentField,
    ContentMention,
    ContentPoll,
    ContentStyle,
} from '../channels/ChannelPreview';
import { filesAPI } from '../../services/api';

export interface RichContentData {
    attachments: ContentAttachment[];
    actions: ContentAction[];
    fields: ContentField[];
    mentions: ContentMention[];
    poll: ContentPoll | null;
    style: ContentStyle | null;
}

interface RichContentEditorProps {
    value: RichContentData;
    onChange: (data: RichContentData) => void;
    /** Optional: show a JSON preview of the payload fields sent to the API. Defaults to true. */
    showJsonPreview?: boolean;
    /**
     * App API key used for uploading files to `/v1/files` when the user picks the
     * "Upload" attachment source. When absent the upload tab is disabled and the
     * caller must use URL or an existing File ID.
     */
    apiKey?: string;
}

const EMPTY_RICH: RichContentData = {
    attachments: [],
    actions: [],
    fields: [],
    mentions: [],
    poll: null,
    style: null,
};

export function emptyRichContent(): RichContentData {
    return { ...EMPTY_RICH, attachments: [], actions: [], fields: [], mentions: [] };
}

export function isRichContentEmpty(data: RichContentData): boolean {
    return data.attachments.length === 0
        && data.actions.length === 0
        && data.fields.length === 0
        && data.mentions.length === 0
        && !data.poll
        && !data.style;
}

/**
 * Merge rich content data into a notification payload's content object.
 *
 * Filters out incomplete entries the user may have left blank in the UI:
 *   - actions without label or (for `link`) url
 *   - fields without key or value
 *   - attachments without any of `url`, `content_base64`, or `file_id`
 *   - mentions without platform_id
 *   - poll choices without label (and the whole poll if it ends up choice-less)
 *
 * The backend rejects any of these as `invalid notification: content.<field>: ...`
 * so dropping them client-side keeps the request from 500-ing.
 */
export function richContentToPayload(data: RichContentData): Record<string, any> {
    const out: Record<string, any> = {};

    const attachments = data.attachments.filter((a) => {
        if (!a) return false;
        const hasURL = !!(a.url && a.url.trim() !== '');
        const hasInline = !!(a.content_base64 && a.content_base64.trim() !== '');
        const hasFileID = !!(a.file_id && a.file_id.trim() !== '');
        return hasURL || hasInline || hasFileID;
    });
    if (attachments.length > 0) out.attachments = attachments;

    const actions = data.actions.filter((a) => {
        if (!a || !a.label || a.label.trim() === '') return false;
        if (a.type === 'link' && (!a.url || a.url.trim() === '')) return false;
        return true;
    });
    if (actions.length > 0) out.actions = actions;

    const fields = data.fields.filter((f) => f && f.key && f.key.trim() !== '' && f.value !== undefined && String(f.value).trim() !== '');
    if (fields.length > 0) out.fields = fields;

    const mentions = data.mentions.filter((m) => m && m.platform_id && m.platform_id.trim() !== '');
    if (mentions.length > 0) out.mentions = mentions;

    if (data.poll) {
        const choices = data.poll.choices.filter((c) => c && c.label && c.label.trim() !== '');
        if (data.poll.question && data.poll.question.trim() !== '' && choices.length >= 2) {
            out.poll = { ...data.poll, choices };
        }
    }

    if (data.style && (data.style.severity || data.style.color)) {
        out.style = data.style;
    }

    return out;
}

type AttachmentSource = 'url' | 'upload' | 'file_id';

function inferAttachmentSource(att: ContentAttachment): AttachmentSource {
    if (att.file_id) return 'file_id';
    if (att.content_base64) return 'upload';
    return 'url';
}

function formatBytes(n?: number): string {
    if (!n || n <= 0) return '';
    if (n < 1024) return `${n} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
    return `${(n / 1024 / 1024).toFixed(2)} MB`;
}

interface AttachmentRowProps {
    attachment: ContentAttachment;
    apiKey?: string;
    onChange: (next: ContentAttachment) => void;
    onRemove: () => void;
}

const AttachmentRow: React.FC<AttachmentRowProps> = ({ attachment, apiKey, onChange, onRemove }) => {
    const [source, setSource] = React.useState<AttachmentSource>(() => inferAttachmentSource(attachment));
    const [uploading, setUploading] = React.useState(false);
    const [progress, setProgress] = React.useState(0);
    const [error, setError] = React.useState<string | null>(null);
    const fileInputRef = React.useRef<HTMLInputElement>(null);

    const switchSource = (next: AttachmentSource) => {
        setSource(next);
        setError(null);
        // Clear sources that no longer apply so the payload stays unambiguous
        // (the backend rejects multi-source attachments with 400
        // attachment_ambiguous_source).
        onChange({
            ...attachment,
            url: next === 'url' ? attachment.url : undefined,
            content_base64: undefined,
            file_id: next === 'file_id' ? attachment.file_id : undefined,
        });
    };

    const handleFilePicked = async (file: File) => {
        if (!apiKey) {
            setError('Upload disabled: no app API key in context.');
            return;
        }
        setUploading(true);
        setError(null);
        setProgress(0);
        try {
            const obj = await filesAPI.upload(apiKey, file, (p) => setProgress(p));
            onChange({
                ...attachment,
                file_id: obj.file_id,
                name: obj.name,
                mime_type: obj.mime_type,
                size: obj.size,
                url: undefined,
                content_base64: undefined,
            });
            setSource('file_id');
        } catch (e: any) {
            const msg =
                e?.response?.data?.error ||
                e?.response?.data?.message ||
                e?.message ||
                'Upload failed';
            setError(typeof msg === 'string' ? msg : JSON.stringify(msg));
        } finally {
            setUploading(false);
        }
    };

    return (
        <div className="flex gap-2 items-start">
            <div className="min-w-0 flex-1 space-y-1">
                <div className="grid grid-cols-2 items-center gap-2 lg:grid-cols-[90px_110px_minmax(0,1fr)_120px]">
                    <Select value={attachment.type} onValueChange={(v) => onChange({ ...attachment, type: v as ContentAttachment['type'] })}>
                        <SelectTrigger aria-label="Attachment type" className="h-8 w-full text-xs max-lg:min-h-11"><SelectValue /></SelectTrigger>
                        <SelectContent>
                            <SelectItem value="image">Image</SelectItem>
                            <SelectItem value="video">Video</SelectItem>
                            <SelectItem value="file">File</SelectItem>
                            <SelectItem value="audio">Audio</SelectItem>
                        </SelectContent>
                    </Select>
                    <Select value={source} onValueChange={(v) => switchSource(v as AttachmentSource)}>
                        <SelectTrigger aria-label="Attachment source" className="h-8 w-full text-xs max-lg:min-h-11"><SelectValue /></SelectTrigger>
                        <SelectContent>
                            <SelectItem value="url">URL</SelectItem>
                            <SelectItem value="upload" disabled={!apiKey}>Upload</SelectItem>
                            <SelectItem value="file_id">File ID</SelectItem>
                        </SelectContent>
                    </Select>

                    {source === 'url' && (
                        <Input
                            aria-label="Attachment URL"
                            value={attachment.url ?? ''}
                            onChange={(e) => onChange({ ...attachment, url: e.target.value })}
                            placeholder="https://..."
                            className="col-span-2 h-8 min-w-0 text-xs max-lg:min-h-11 lg:col-span-1"
                        />
                    )}

                    {source === 'upload' && (
                        <div className="col-span-2 flex min-w-0 items-center gap-2 lg:col-span-1">
                            <input
                                ref={fileInputRef}
                                type="file"
                                className="hidden"
                                onChange={(e) => {
                                    const f = e.target.files?.[0];
                                    if (f) void handleFilePicked(f);
                                    e.target.value = '';
                                }}
                            />
                            <Button
                                type="button"
                                size="sm"
                                variant="outline"
                                className="h-8 text-xs max-lg:min-h-11"
                                disabled={uploading || !apiKey}
                                onClick={() => fileInputRef.current?.click()}
                            >
                                {uploading ? (
                                    <><Loader2 className="h-3.5 w-3.5 mr-1 animate-spin" />Uploading {(progress * 100).toFixed(0)}%</>
                                ) : (
                                    <><Upload className="h-3.5 w-3.5 mr-1" />{attachment.file_id ? 'Replace file' : 'Pick file'}</>
                                )}
                            </Button>
                            {attachment.file_id && !uploading && (
                                <span className="text-[11px] text-muted-foreground truncate max-w-[240px]">
                                    {attachment.name || attachment.file_id}{attachment.size ? ` \u00b7 ${formatBytes(attachment.size)}` : ''}
                                </span>
                            )}
                        </div>
                    )}

                    {source === 'file_id' && (
                        <Input
                            aria-label="Attachment file ID"
                            value={attachment.file_id ?? ''}
                            onChange={(e) => {
                                const v = e.target.value;
                                // If the user pasted a URL into the File ID
                                // input, auto-correct: route it to the URL
                                // source instead. Mirrors the server-side
                                // ErrInvalidFileID check and prevents the
                                // notification from dead-lettering on the
                                // worker for "file repo: get: [400]".
                                if (/^https?:\/\//i.test(v.trim())) {
                                    setError("That looks like a URL — switched source to URL. Use File ID only for ids returned by POST /v1/files.");
                                    onChange({ ...attachment, file_id: undefined, url: v.trim() });
                                    setSource('url');
                                    return;
                                }
                                setError(null);
                                onChange({ ...attachment, file_id: v });
                            }}
                            placeholder="file_xxxxxxxxxxxx"
                            className="col-span-2 h-8 min-w-0 font-mono text-xs max-lg:min-h-11 lg:col-span-1"
                        />
                    )}

                    <Input
                        aria-label="Attachment alt text"
                        value={attachment.alt_text ?? ''}
                        onChange={(e) => onChange({ ...attachment, alt_text: e.target.value })}
                        placeholder="Alt text"
                        className="col-span-2 h-8 min-w-0 text-xs max-lg:min-h-11 lg:col-span-1"
                    />
                </div>
                {error && <p className="text-[11px] text-red-500">{error}</p>}
            </div>
            <Button type="button" variant="ghost" size="sm" aria-label="Remove attachment" className="h-8 max-lg:min-h-11 max-lg:min-w-11" onClick={onRemove}>
                <X className="h-3.5 w-3.5" />
            </Button>
        </div>
    );
};

const RichContentEditor: React.FC<RichContentEditorProps> = ({ value, onChange, showJsonPreview = true, apiKey }) => {
    const update = (patch: Partial<RichContentData>) => onChange({ ...value, ...patch });
    const payloadPreview = richContentToPayload(value);

    return (
        <div className="rounded-lg border border-border/70 bg-muted/25 p-3">
            <div className="flex flex-wrap items-center gap-2 mb-3">
                <span className="shrink-0 text-sm font-medium">Rich Content</span>
                <Badge variant="outline" className="text-[10px]">Webhook / Discord / Slack / Teams</Badge>
            </div>
            <Tabs defaultValue="attachments" className="w-full">
                <TabsList className="h-auto group-data-horizontal/tabs:h-auto w-full flex-wrap justify-start gap-1">
                    <TabsTrigger value="attachments" className="min-h-11 min-w-11 flex-auto shrink-0 text-xs">
                        Attachments {value.attachments.length > 0 && <Badge variant="secondary" className="ml-1 text-[10px]">{value.attachments.length}</Badge>}
                    </TabsTrigger>
                    <TabsTrigger value="actions" className="min-h-11 min-w-11 flex-auto shrink-0 text-xs">
                        Actions {value.actions.length > 0 && <Badge variant="secondary" className="ml-1 text-[10px]">{value.actions.length}</Badge>}
                    </TabsTrigger>
                    <TabsTrigger value="fields" className="min-h-11 min-w-11 flex-auto shrink-0 text-xs">
                        Fields {value.fields.length > 0 && <Badge variant="secondary" className="ml-1 text-[10px]">{value.fields.length}</Badge>}
                    </TabsTrigger>
                    <TabsTrigger value="poll" className="min-h-11 min-w-11 flex-auto shrink-0 text-xs">
                        Poll {value.poll && <Badge variant="secondary" className="ml-1 text-[10px]">1</Badge>}
                    </TabsTrigger>
                    <TabsTrigger value="style" className="min-h-11 min-w-11 flex-auto shrink-0 text-xs">Style</TabsTrigger>
                    {showJsonPreview && (
                        <TabsTrigger value="json" className="min-h-11 min-w-11 flex-auto shrink-0 text-xs">Generic preview</TabsTrigger>
                    )}
                </TabsList>

                {/* Attachments Tab */}
                <TabsContent value="attachments" className="mt-2 space-y-2">
                    {value.attachments.map((att, i) => (
                        <AttachmentRow
                            key={i}
                            attachment={att}
                            apiKey={apiKey}
                            onChange={(next) => {
                                const list = [...value.attachments];
                                list[i] = next;
                                update({ attachments: list });
                            }}
                            onRemove={() => {
                                update({ attachments: value.attachments.filter((_, j) => j !== i) });
                            }}
                        />
                    ))}
                    {value.attachments.length < 10 && (
                        <Button type="button" variant="outline" size="sm" className="text-xs max-lg:min-h-11" onClick={() => {
                            update({ attachments: [...value.attachments, { type: 'image', url: '' }] });
                        }}><Plus className="h-3.5 w-3.5 mr-1" />Add Attachment</Button>
                    )}
                    <p className="text-[11px] text-muted-foreground">
                        Up to 10 attachments. Each row picks one source: a public URL, an uploaded file
                        (stored as a managed <code>file_id</code>), or a pre-existing <code>file_id</code>.
                        {!apiKey && <> Uploads are disabled here \u2014 no app API key in context.</>}
                    </p>
                </TabsContent>

                {/* Actions Tab */}
                <TabsContent value="actions" className="mt-2 space-y-2">
                    {value.actions.map((act, i) => (
                        <div key={i} className="grid grid-cols-2 items-center gap-2 lg:grid-cols-[90px_120px_minmax(0,1fr)_90px_auto]">
                            <Select value={act.type} onValueChange={v => {
                                const next = [...value.actions];
                                next[i] = { ...next[i], type: v };
                                update({ actions: next });
                            }}>
                                <SelectTrigger aria-label="Action type" className="h-8 w-full text-xs max-lg:min-h-11"><SelectValue /></SelectTrigger>
                                <SelectContent>
                                    <SelectItem value="link">Link</SelectItem>
                                    <SelectItem value="submit">Submit</SelectItem>
                                    <SelectItem value="dismiss">Dismiss</SelectItem>
                                </SelectContent>
                            </Select>
                            <Input
                                aria-label="Action button label"
                                value={act.label}
                                onChange={e => {
                                    const next = [...value.actions];
                                    next[i] = { ...next[i], label: e.target.value };
                                    update({ actions: next });
                                }}
                                placeholder="Button label"
                                className="h-8 min-w-0 text-xs max-lg:min-h-11"
                            />
                            {act.type === 'link' && (
                                <Input
                                    aria-label="Action URL"
                                    value={act.url || ''}
                                    onChange={e => {
                                        const next = [...value.actions];
                                        next[i] = { ...next[i], url: e.target.value };
                                        update({ actions: next });
                                    }}
                                    placeholder="https://..."
                                    className="col-span-2 h-8 min-w-0 text-xs max-lg:min-h-11 lg:col-span-1"
                                />
                            )}
                            <Select value={act.style || 'default'} onValueChange={v => {
                                const next = [...value.actions];
                                next[i] = { ...next[i], style: v };
                                update({ actions: next });
                            }}>
                                <SelectTrigger aria-label="Action appearance" className="h-8 w-full text-xs max-lg:min-h-11 lg:col-start-4"><SelectValue /></SelectTrigger>
                                <SelectContent>
                                    <SelectItem value="default">Default</SelectItem>
                                    <SelectItem value="primary">Primary</SelectItem>
                                    <SelectItem value="danger">Danger</SelectItem>
                                </SelectContent>
                            </Select>
                            <Button type="button" variant="ghost" size="sm" aria-label="Remove action" className="h-8 justify-self-end max-lg:min-h-11 max-lg:min-w-11" onClick={() => {
                                update({ actions: value.actions.filter((_, j) => j !== i) });
                            }}><X className="h-3.5 w-3.5" /></Button>
                        </div>
                    ))}
                    {value.actions.length < 5 && (
                        <Button type="button" variant="outline" size="sm" className="text-xs max-lg:min-h-11" onClick={() => {
                            update({ actions: [...value.actions, { type: 'link', label: '', url: '' }] });
                        }}><Plus className="h-3.5 w-3.5 mr-1" />Add Action</Button>
                    )}
                    <p className="text-[11px] text-muted-foreground">Up to 5 buttons. Links render as clickable buttons/URLs per platform.</p>
                </TabsContent>

                {/* Fields Tab */}
                <TabsContent value="fields" className="mt-2 space-y-2">
                    {value.fields.map((fld, i) => (
                        <div key={i} className="grid grid-cols-2 items-center gap-2 lg:grid-cols-[120px_minmax(0,1fr)_auto_auto]">
                            <Input
                                aria-label="Field name"
                                value={fld.key}
                                onChange={e => {
                                    const next = [...value.fields];
                                    next[i] = { ...next[i], key: e.target.value };
                                    update({ fields: next });
                                }}
                                placeholder="Key"
                                className="h-8 min-w-0 text-xs max-lg:min-h-11"
                            />
                            <Input
                                aria-label="Field value"
                                value={fld.value}
                                onChange={e => {
                                    const next = [...value.fields];
                                    next[i] = { ...next[i], value: e.target.value };
                                    update({ fields: next });
                                }}
                                placeholder="Value"
                                className="h-8 min-w-0 text-xs max-lg:min-h-11"
                            />
                            <label className="flex items-center gap-1 whitespace-nowrap text-xs max-lg:min-h-11">
                                <Checkbox
                                    checked={fld.inline ?? false}
                                    onCheckedChange={(checked) => {
                                        const next = [...value.fields];
                                        next[i] = { ...next[i], inline: !!checked };
                                        update({ fields: next });
                                    }}
                                />
                                Inline
                            </label>
                            <Button type="button" variant="ghost" size="sm" aria-label="Remove field" className="h-8 justify-self-end max-lg:min-h-11 max-lg:min-w-11" onClick={() => {
                                update({ fields: value.fields.filter((_, j) => j !== i) });
                            }}><X className="h-3.5 w-3.5" /></Button>
                        </div>
                    ))}
                    {value.fields.length < 25 && (
                        <Button type="button" variant="outline" size="sm" className="text-xs max-lg:min-h-11" onClick={() => {
                            update({ fields: [...value.fields, { key: '', value: '', inline: false }] });
                        }}><Plus className="h-3.5 w-3.5 mr-1" />Add Field</Button>
                    )}
                    <p className="text-[11px] text-muted-foreground">Up to 25 key-value fields. Inline fields render side-by-side on supported platforms.</p>
                </TabsContent>

                {/* Poll Tab */}
                <TabsContent value="poll" className="mt-2 space-y-2">
                    <PollEditor
                        poll={value.poll}
                        onChange={(poll) => update({ poll })}
                    />
                </TabsContent>

                {/* Style Tab */}
                <TabsContent value="style" className="mt-2 space-y-3">
                    <div className="space-y-1.5">
                        <Label className="text-xs">Severity</Label>
                        <Select
                            value={value.style?.severity || 'none'}
                            onValueChange={v => {
                                if (v === 'none') {
                                    update({ style: value.style?.color ? { color: value.style.color } : null });
                                } else {
                                    update({ style: { ...value.style, severity: v as any } });
                                }
                            }}
                        >
                            <SelectTrigger aria-label="Severity" className="h-8 w-[160px] text-xs max-lg:min-h-11"><SelectValue /></SelectTrigger>
                            <SelectContent>
                                <SelectItem value="none">None</SelectItem>
                                <SelectItem value="info">Info (blue)</SelectItem>
                                <SelectItem value="success">Success (green)</SelectItem>
                                <SelectItem value="warning">Warning (orange)</SelectItem>
                                <SelectItem value="danger">Danger (red)</SelectItem>
                            </SelectContent>
                        </Select>
                    </div>
                    <div className="space-y-1.5">
                        <Label className="text-xs">Color Override (hex)</Label>
                        <Input
                            aria-label="Color Override (hex)"
                            value={value.style?.color || ''}
                            onChange={e => {
                                const color = e.target.value;
                                if (!color && !value.style?.severity) {
                                    update({ style: null });
                                } else {
                                    update({ style: { ...value.style, color: color || undefined } });
                                }
                            }}
                            placeholder="#3498DB"
                            className="h-8 w-[160px] font-mono text-xs max-lg:min-h-11"
                        />
                    </div>
                </TabsContent>

                {/* JSON Preview */}
                {showJsonPreview && (
                    <TabsContent value="json" className="mt-2 space-y-2">
                        <div className="rounded-md border border-border bg-background/60 p-3">
                            <div className="text-[11px] text-muted-foreground mb-2">
                                This is the exact shape sent to the API as top-level rich fields (not inside template data).
                            </div>
                            <pre className="max-h-[260px] overflow-auto rounded bg-black/90 p-3 text-[11px] text-green-200">
                                {JSON.stringify(payloadPreview, null, 2)}
                            </pre>
                        </div>
                    </TabsContent>
                )}
            </Tabs>
        </div>
    );
};

// ── Poll sub-editor ──

interface PollEditorProps {
    poll: ContentPoll | null;
    onChange: (poll: ContentPoll | null) => void;
}

const PollEditor: React.FC<PollEditorProps> = ({ poll, onChange }) => {
    const questionId = React.useId();
    if (!poll) {
        return (
            <div className="text-center py-3">
                <p className="text-xs text-muted-foreground mb-2">No poll configured.</p>
                <Button type="button" variant="outline" size="sm" className="text-xs max-lg:min-h-11" onClick={() => {
                    onChange({ question: '', choices: [{ label: '' }, { label: '' }] });
                }}><Plus className="h-3.5 w-3.5 mr-1" />Add Poll</Button>
            </div>
        );
    }

    return (
        <div className="space-y-2">
            <div className="flex justify-between items-center">
                <Label htmlFor={questionId} className="text-xs">Question</Label>
                <Button type="button" variant="ghost" size="sm" className="h-6 text-xs text-destructive max-lg:min-h-11" onClick={() => onChange(null)}>
                    Remove Poll
                </Button>
            </div>
            <Input
                id={questionId}
                value={poll.question}
                onChange={e => onChange({ ...poll, question: e.target.value })}
                placeholder="What do you think?"
                className="h-8 text-xs max-lg:min-h-11"
            />
            <Label className="text-xs">Choices (2-10)</Label>
            {poll.choices.map((ch, i) => (
                <div key={i} className="flex gap-2 items-center">
                    <Input
                        aria-label={`Choice ${i + 1} emoji`}
                        value={ch.emoji || ''}
                        onChange={e => {
                            const next = [...poll.choices];
                            next[i] = { ...next[i], emoji: e.target.value };
                            onChange({ ...poll, choices: next });
                        }}
                        placeholder="🎉"
                        className="h-8 w-[50px] shrink-0 text-xs max-lg:min-h-11"
                    />
                    <Input
                        aria-label={`Choice ${i + 1}`}
                        value={ch.label}
                        onChange={e => {
                            const next = [...poll.choices];
                            next[i] = { ...next[i], label: e.target.value };
                            onChange({ ...poll, choices: next });
                        }}
                        placeholder={`Choice ${i + 1}`}
                        className="h-8 min-w-0 flex-1 text-xs max-lg:min-h-11"
                    />
                    {poll.choices.length > 2 && (
                        <Button type="button" variant="ghost" size="sm" aria-label={`Remove choice ${i + 1}`} className="h-8 max-lg:min-h-11 max-lg:min-w-11" onClick={() => {
                            onChange({ ...poll, choices: poll.choices.filter((_, j) => j !== i) });
                        }}><X className="h-3.5 w-3.5" /></Button>
                    )}
                </div>
            ))}
            {poll.choices.length < 10 && (
                <Button type="button" variant="outline" size="sm" className="text-xs max-lg:min-h-11" onClick={() => {
                    onChange({ ...poll, choices: [...poll.choices, { label: '' }] });
                }}><Plus className="h-3.5 w-3.5 mr-1" />Add Choice</Button>
            )}
            <label className="flex items-center gap-2 text-xs max-lg:min-h-11">
                <Checkbox
                    checked={poll.multi_select ?? false}
                    onCheckedChange={(checked) => onChange({ ...poll, multi_select: !!checked })}
                />
                Allow multiple selections
            </label>
        </div>
    );
};

export default RichContentEditor;
