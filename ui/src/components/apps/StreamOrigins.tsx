import { Button } from '../ui/button';
import { Textarea } from '../ui/textarea';

type Props = {
    origins?: string[];
    saved?: string[];
    onChange: (origins: string[] | undefined) => void;
};

export function StreamOrigins({ origins, saved, onChange }: Props) {
    const changed = JSON.stringify(origins) !== JSON.stringify(saved);
    return (
        <div className="min-w-0 space-y-2 rounded-lg border p-3 [overflow-wrap:anywhere]">
            <h4 className="text-sm font-medium">Websites for live notifications</h4>
            <p className="text-sm text-muted-foreground">
                Choose which websites can open subscriber streams (SSE) for this application.
                Each subscriber still needs a short-lived token from your server. Keep your app key on the server.
            </p>
            {origins === undefined ? (
                <>
                    <p className="text-sm">This app uses the existing server policy. No app-specific website list is set.</p>
                    <Button type="button" variant="outline" className="min-h-11" onClick={() => onChange([])}>
                        Choose websites
                    </Button>
                </>
            ) : (
                <>
                    <label htmlFor="streamOrigins" className="block text-sm font-medium">Allowed websites</label>
                    <Textarea id="streamOrigins" aria-describedby="streamOriginHelp" spellCheck={false}
                        rows={3} placeholder="https://shop.example.com" className="min-h-24 w-full text-base"
                        value={origins.join('\n')} onChange={event => onChange(event.target.value.split('\n'))} />
                    <p id="streamOriginHelp" className="text-sm text-muted-foreground">
                        Enter one website per line, up to 50. Include https:// and the port if needed.
                        Use HTTP only for local testing. Leave out paths and wildcards.
                    </p>
                    {!origins.some(value => value.trim()) && (
                        <p role="status" className="text-sm font-medium">No websites will be allowed to open new subscriber streams.</p>
                    )}
                    {changed && (
                        <div className="flex flex-wrap items-center gap-2">
                            <p className="min-w-0 flex-1 basis-44 text-sm">Save Configuration applies this list to new connections.</p>
                            <Button type="button" variant="outline" className="min-h-11" onClick={() => onChange(saved)}>Undo changes</Button>
                        </div>
                    )}
                </>
            )}
        </div>
    );
}
