import { useEffect, useState } from 'react';
import { Check, ChevronsUpDown } from 'lucide-react';
import { applicationsAPI, type ApplicationSummary } from '../../services/api';
import { useAuth } from '../../contexts/AuthContext';
import { Button } from '../ui/button';
import { Input } from '../ui/input';
import { GuardedLink, NavigationSheet, useNavigation } from './NavigationProvider';

function ApplicationChoices() {
  const navigation = useNavigation();
  const [rows, setRows] = useState<ApplicationSummary[]>([]);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true); setFailed(false); setRows([]);
    async function load() {
      const summaries = new Map<string, ApplicationSummary>();
      try {
        for (let page = 1; ; page++) {
          const result = await applicationsAPI.listPage(page, controller.signal);
          if (controller.signal.aborted) return;
          const previous = summaries.size;
          for (const row of result.applications) summaries.set(row.app_id, row);
          setRows([...summaries.values()]);
          if (!result.applications.length || summaries.size === previous || page * result.page_size >= result.total_count) break;
        }
      } catch {
        if (!controller.signal.aborted) { setRows([]); setFailed(true); }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }
    void load();
    return () => controller.abort();
  }, [attempt]);
  const query = search.trim().toLocaleLowerCase();
  const matches = rows.filter(row => `${row.app_name} ${row.app_id}`.toLocaleLowerCase().includes(query));
  return <div className="min-h-0 space-y-4 overflow-y-auto overscroll-contain">
    <Input autoFocus aria-label="Search applications" placeholder="Search applications" value={search} onChange={event => setSearch(event.target.value)} className="h-11 shrink-0" />
    <div className="max-h-[40dvh] min-h-12 overflow-y-auto overscroll-contain" aria-label="Applications">
      {loading && <p role="status" className="p-3 text-muted-foreground">Loading applications…</p>}
      {failed ? <div role="alert" className="space-y-3 p-3"><p>Could not load applications. Please try again.</p><Button variant="outline" onClick={() => setAttempt(value => value + 1)}>Retry applications</Button></div> : matches.map(row => {
        const prefix = row.app_id.slice(0, 8);
        const identifier = rows.some(other => other.app_id !== row.app_id && other.app_id.startsWith(prefix)) ? row.app_id : prefix;
        return <Button key={row.app_id} variant="ghost" className="h-auto min-h-12 w-full justify-start gap-3 py-3 text-left" aria-label={`${row.app_name} — ${row.app_id}`} aria-current={row.app_id === navigation.appID ? 'true' : undefined}
          onClick={() => row.app_id === navigation.appID ? navigation.closeOverlay() : navigation.navigateTo(`/apps/${encodeURIComponent(row.app_id)}?tab=overview`)}>
          <span className="min-w-0 flex-1"><span className="block truncate font-medium">{row.app_name}</span><span className="block truncate text-xs text-muted-foreground">ID: {identifier}</span></span>
          {row.app_id === navigation.appID && <Check className="size-4 shrink-0" aria-label="Current application" />}
        </Button>;
      })}
      {!loading && !failed && !matches.length && <p role="status" className="p-3 text-muted-foreground">No applications match your search.</p>}
    </div>
    <div className="grid shrink-0 gap-1 border-t pt-2">
      <GuardedLink className="flex min-h-11 items-center px-3" to="/apps">All applications</GuardedLink>
      <Button variant="ghost" className="min-h-11 justify-start" onClick={navigation.openWorkspace}>Workspace &amp; account</Button>
      <GuardedLink className="flex min-h-11 items-center px-3" to="/docs/getting-started">Help &amp; documentation</GuardedLink>
    </div>
  </div>;
}

export function ApplicationSwitcher({ name }: { name: string }) {
  const navigation = useNavigation();
  const { user } = useAuth();
  return <>
    <Button variant="ghost" aria-label="Switch application" data-navigation-trigger aria-haspopup="dialog" aria-expanded={navigation.overlay === 'applications'} className="h-11 min-w-0 max-w-full gap-2 px-2" onClick={() => navigation.openOverlay('applications')}>
      <span className="truncate" title={name}>{name}</span><ChevronsUpDown className="size-4 shrink-0" />
    </Button>
    <NavigationSheet kind="applications" title="Switch application">
      {navigation.overlay === 'applications' && <ApplicationChoices key={`${user?.user_id}:${navigation.appID}`} />}
    </NavigationSheet>
  </>;
}
