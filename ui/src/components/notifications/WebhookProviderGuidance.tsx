import { Link } from 'react-router-dom';

interface Props {
    appId?: string;
    empty?: boolean;
    loading?: boolean;
    error?: string | null;
}

export function WebhookProviderGuidance({ appId, empty, loading, error }: Props) {
    return <div className="text-sm text-muted-foreground space-y-1">
        {loading ? <p role="status">Loading webhook providers...</p>
            : error ? <p role="alert">Webhook providers could not be loaded. Open Providers to retry.</p>
                : <p>{empty ? 'No webhook providers configured. ' : ''}Configure Discord, Slack, Microsoft Teams or a custom destination in Providers. The saved provider determines the payload format.</p>}
        {appId && <Link className="inline-flex min-h-11 items-center underline underline-offset-4" to={`/apps/${encodeURIComponent(appId)}?tab=providers`}>Manage webhook providers</Link>}
    </div>;
}
