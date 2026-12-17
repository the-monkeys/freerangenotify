import { Button } from '../ui/button';
import { Textarea } from '../ui/textarea';

type Props = {
    kind?: 'stream' | 'api';
    origins?: string[];
    saved?: string[];
    onChange: (origins: string[] | undefined) => void;
};

export function StreamOrigins({ origins, saved, onChange, kind = 'stream' }: Props) {
    const api = kind === 'api';
    const id = api ? 'apiOrigins' : 'streamOrigins';
    const help = api ? 'apiOriginHelp' : 'streamOriginHelp';
    const changed = JSON.stringify(origins) !== JSON.stringify(saved);
    return (
        <div className="min-w-0 space-y-2 rounded-lg border p-3 [overflow-wrap:anywhere]">
            <h4 className="text-sm font-medium">{api ? 'Websites for API requests (CORS)' : 'Websites for live notifications'}</h4>
            <p className="text-sm text-muted-foreground">
                {api ? (
                    <>Restrict which websites can make requests using application or environment keys.
                        This does not grant access. Use your backend to authenticate requests and keep your app key on the server.
                        For browser preflight checks, include the public <code>app_id</code> in the query.
                        Server requests without an Origin header and dashboard sessions are unaffected.</>
                ) : (
                    <>Choose which websites can open subscriber streams (SSE) for this application.
                        Each subscriber still needs a short-lived token from your server. Keep your app key on the server.</>
                )}
            </p>
            {origins === undefined ? (
                <>
                    <p className="text-sm">This app uses the existing server policy. No app-specific website list is set.</p>
                    <Button type="button" variant="outline" className="min-h-11" onClick={() => onChange([])}>
                        {api ? 'Choose API websites' : 'Choose websites'}
                    </Button>
                </>
            ) : (
                <>
                    <label htmlFor={id} className="block text-sm font-medium">{api ? 'Allowed API websites' : 'Allowed websites'}</label>
                    <Textarea id={id} aria-describedby={help} spellCheck={false}
                        rows={3} placeholder="https://shop.example.com" className="min-h-24 w-full text-base"
                        value={origins.join('\n')} onChange={event => onChange(event.target.value.split('\n'))} />
                    <p id={help} className="text-sm text-muted-foreground">
                        Enter one website per line, up to 50. Include https:// and the port if needed.
                        Use HTTP only for local testing. Leave out paths and wildcards.
                    </p>
                    {!origins.some(value => value.trim()) && (
                        <p role="status" className="text-sm font-medium">
                            {api ? 'No websites will be allowed to make API requests with these keys.' : 'No websites will be allowed to open new subscriber streams.'}
                        </p>
                    )}
                    {changed && (
                        <div className="flex flex-wrap items-center gap-2">
                            <p className="min-w-0 flex-1 basis-44 text-sm">Save Configuration applies this list to new {api ? 'requests' : 'connections'}.</p>
                            <Button type="button" variant="outline" className="min-h-11" aria-label={api ? "Undo changes to API websites" : undefined} onClick={() => onChange(saved)}>Undo changes</Button>
                        </div>
                    )}
                </>
            )}
        </div>
    );
}
