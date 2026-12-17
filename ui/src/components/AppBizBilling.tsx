import { lazy, Suspense, useState, useTransition } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { bizBillingAPI } from '../services/api';
import type { TeamRole } from '../types';
import type { BillingMode } from '../types/bizBilling';
import { Button } from './ui/button';
import { Card, CardHeader, CardTitle, CardContent } from './ui/card';
import BizBillingSetup from './biz-billing/BizBillingSetup';
import BizBillingSettings from './biz-billing/BizBillingSettings';
import BizBillingCatalog from './biz-billing/BizBillingCatalog';
import { BillingLoadError } from './biz-billing/BillingForm';
import { useBizBillingResource } from './biz-billing/useBizBillingResource';
import { BillingActions } from './biz-billing/BillingActions';
import { billingViews as views, BillingSectionNavigation, type BillingView as View } from './navigation/BillingSectionNavigation';
import { useNavigation } from './navigation/NavigationProvider';

const Invoices = lazy(() => import('./biz-billing/BizBillingInvoices'));
const Subscriptions = lazy(() => import('./biz-billing/BizBillingSubscriptions'));
const Payments = lazy(() => import('./biz-billing/BizBillingPayments'));
const Deliveries = lazy(() => import('./biz-billing/BizBillingDeliveries'));
const Overview = lazy(() => import('./biz-billing/BizBillingOverview'));
const Sales = lazy(() => import('./biz-billing/BizBillingSalesPanel'));
const Operations = lazy(() => import('./biz-billing/BizBillingOpsPanel'));
const Insights = lazy(() => import('./biz-billing/BizBillingInsightsPanel'));
type Props = { apiKey: string; appId: string; role?: TeamRole; ownerId?: string };

function BillingShell({ apiKey, appId, role, ownerId }: Props) {
  const { user } = useAuth();
  const [params] = useSearchParams();
  const navigation = useNavigation();
  const value = params.get('billing_view');
  const view: View = views.includes(value as View) ? value as View : 'setup';
  const canManage = role ? ['owner', 'admin', 'editor'].includes(role) : !!ownerId && ownerId === user?.user_id;
  const [mode, setMode] = useState<BillingMode>('test');
  const [advanced, setAdvanced] = useState('sales');
  const [switchingAdvanced, startAdvancedTransition] = useTransition();
  const preferences = useBizBillingResource(`${appId}:preferences`, signal => bizBillingAPI.getBillingConfig(apiKey, 'preferences', signal));
  function navigate(next: View) {
    if (next === view) { if (navigation.overlay === 'billing') navigation.closeOverlay(); return; }
    const updated = new URLSearchParams(params);
    updated.delete('nav'); updated.delete('menu'); updated.set('billing_view', next);
    navigation.navigateTo(`/apps/${appId}?${updated}`);
  }
  function changeMode(next: BillingMode) {
    if (next === mode) return;
    if (!window.dispatchEvent(new Event('billing:payment-mode-change', { cancelable: true })) && !window.confirm('Discard unsaved payment-account credentials?')) return;
    setMode(next);
  }
  return <section className="billing-workspace min-w-0" aria-label="Business billing">
    <Card className="min-w-0 overflow-visible bg-card/60 shadow-sm">
    <CardHeader className="[@media(min-height:36rem)]:sticky top-14 z-30 rounded-t-xl bg-card pb-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0 space-y-1 sm:flex-1"><CardTitle className="text-xl"><h2>Business billing</h2></CardTitle><p className="text-sm text-muted-foreground">Bill your own customers for your products and services.</p></div>
        <BillingSectionNavigation view={view} onNavigate={navigate} />
      </div>
    </CardHeader>
    <CardContent className="min-w-0 space-y-5">
    {!canManage && <p role="status" className="rounded-md border p-3 text-sm">Read-only billing access</p>}
    {preferences.error ? <BillingLoadError label="currency preferences" retry={preferences.retry} /> : null}
    {view === 'setup' && <BizBillingSetup apiKey={apiKey} appId={appId} canManage={canManage} currency={preferences.data?.default_currency ?? 'INR'} mode={mode} onMode={changeMode} onSettings={() => navigate('settings')} onCatalog={() => navigate('catalog')} />}
    {view === 'settings' && <BizBillingSettings apiKey={apiKey} appId={appId} canManage={canManage} mode={mode} onMode={changeMode} onCurrencySaved={preferences.retry} />}
    {view === 'catalog' && <BizBillingCatalog apiKey={apiKey} appId={appId} canManage={canManage} preferences={preferences.error ? undefined : preferences.data} />}
    <BillingActions apiKey={apiKey} scope={`${appId}:${user?.user_id}`} actorID={user?.user_id??''}>
    <Suspense fallback={<p role="status">Loading billing section…</p>}>
      {view==='overview'&&<Overview apiKey={apiKey} appId={appId}/>}
      {view==='subscriptions'&&<Subscriptions apiKey={apiKey} appId={appId} canManage={canManage} preferences={preferences.error?undefined:preferences.data}/>}
      {view==='invoices'&&<Invoices apiKey={apiKey} appId={appId} canManage={canManage} preferences={preferences.error?undefined:preferences.data}/>}
      {view==='payments'&&<Payments apiKey={apiKey} appId={appId} canManage={canManage}/>}
      {view==='deliveries'&&<Deliveries apiKey={apiKey} appId={appId} canManage={canManage}/>}
      {view === 'advanced' && <div className="min-w-0 space-y-4">
        <div className="flex flex-wrap gap-2">
          {['sales', 'operations', 'insights'].map(item => <Button
            key={item}
            variant={advanced === item ? 'default' : 'outline'}
            onClick={() => startAdvancedTransition(() => setAdvanced(item))}
          >{item[0].toUpperCase() + item.slice(1)}</Button>)}
        </div>
        <span role="status" className="sr-only">{switchingAdvanced ? 'Loading advanced section…' : ''}</span>
        <fieldset disabled={!canManage || switchingAdvanced} aria-busy={switchingAdvanced} className="min-w-0">
          {advanced === 'sales' && <Sales apiKey={apiKey} />}
          {advanced === 'operations' && <Operations apiKey={apiKey} />}
          {advanced === 'insights' && <Insights apiKey={apiKey} />}
        </fieldset>
      </div>}
    </Suspense>
    </BillingActions>
    </CardContent>
    </Card>
  </section>;
}
export default function AppBizBilling(props: Props) { return <BillingShell key={props.appId} {...props} />; }
