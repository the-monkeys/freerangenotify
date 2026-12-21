import { useState } from 'react';
import { CreditCard, MoreHorizontal } from 'lucide-react';
import { ALL_TABS, TAB_GROUPS, VALID_TABS, type TabDef, type TabId } from '../../config/appDetailNav';
import { useSearchParams } from 'react-router-dom';
import { Input } from '../ui/input';
import { Button } from '../ui/button';
import { GuardedLink, useNavigation } from './NavigationProvider';
import { UpcomingNavItem } from './UpcomingNavItem';

const primary: TabId[] = ['overview', 'users', 'notifications', 'biz-billing'];
const label = (tab: TabDef) => tab.id === 'overview' ? 'Home' : tab.id === 'biz-billing' ? 'Business billing' : tab.label;

export function AppBottomNavigation() {
  const navigation = useNavigation();
  const [params] = useSearchParams();
  if (!navigation.appID || !navigation.compact) return null;
  const tabParam = params.get('tab') as TabId | null;
  const selected = tabParam && VALID_TABS.includes(tabParam) ? tabParam : 'overview';
  const style = 'flex min-h-14 min-w-0 flex-col items-center justify-center gap-1 rounded-lg px-1 text-[11px] text-muted-foreground aria-[current=page]:bg-primary aria-[current=page]:text-primary-foreground aria-[current=page]:font-semibold';
  return <nav aria-label="Application navigation" className="fixed inset-x-0 bottom-0 z-40 grid grid-cols-[1fr_minmax(max-content,1fr)_minmax(max-content,1fr)_1fr_1fr] border-t border-border bg-background px-2 pt-1 pb-[max(0.25rem,env(safe-area-inset-bottom))] lg:hidden">
    {primary.map(id => {
      const tab = ALL_TABS.find(item => item.id === id)!;
      return <GuardedLink key={id} to={navigation.tabHref(id)} aria-label={label(tab)} aria-current={!navigation.more && selected === id ? 'page' : undefined} className={style}>{tab.icon}<span>{id === 'biz-billing' ? 'Billing' : label(tab)}</span></GuardedLink>;
    })}
    <GuardedLink to={navigation.moreHref} className={style} aria-current={navigation.more || !primary.includes(selected) ? 'page' : undefined}><MoreHorizontal className="size-4" /><span>More</span></GuardedLink>
  </nav>;
}

export function AppMoreNavigation() {
  const navigation = useNavigation();
  const [search, setSearch] = useState('');
  const query = search.trim().toLocaleLowerCase();
  const matches = (tab: TabDef) => `${label(tab)}${tab.upcoming ? ' Upcoming' : ''}`.toLocaleLowerCase().includes(query);
  return <section className="mx-auto max-w-3xl space-y-5" aria-label="More application tools">
    <h1 className="text-2xl font-semibold">More</h1>
    <Input aria-label="Find a tool" placeholder="Find a tool" value={search} onChange={event => setSearch(event.target.value)} className="h-11" />
    <nav aria-label="All application tools" className="space-y-5">
      {TAB_GROUPS.map(group => {
        const tabs = group.tabs.filter(tab => !primary.includes(tab.id) && matches(tab));
        return tabs.length ? <section key={group.label}><h2 className="mb-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">{group.label}</h2><div className="divide-y rounded-xl border">
          {tabs.map(tab => tab.upcoming
            ? <UpcomingNavItem key={tab.id} label={tab.label} icon={tab.icon} className="flex min-h-12 items-center gap-3 px-4 py-2 text-left text-sm" />
            : <GuardedLink key={tab.id} to={navigation.tabHref(tab.id)} className="flex min-h-12 items-center gap-3 px-4 py-2 hover:bg-muted">{tab.icon}<span>{label(tab)}</span></GuardedLink>)}
        </div></section> : null;
      })}
      {!ALL_TABS.some(tab => !primary.includes(tab.id) && matches(tab)) && <p role="status" className="text-sm text-muted-foreground">No tools match your search.</p>}
    </nav>
    <div className="space-y-2 border-t pt-4">
      <GuardedLink to="/billing" className="flex min-h-11 items-center justify-center gap-2 rounded-lg border px-3 text-sm font-medium hover:bg-muted"><CreditCard className="size-4" />Billing &amp; Licensing</GuardedLink>
      <Button variant="outline" className="min-h-11 w-full" onClick={navigation.openWorkspace}>Workspace &amp; account</Button>
      <GuardedLink to="/docs/getting-started" className="flex min-h-11 items-center justify-center text-sm">Help &amp; documentation</GuardedLink>
    </div>
  </section>;
}
