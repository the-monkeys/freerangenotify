import { useId } from 'react';
import { Check, ChevronDown } from 'lucide-react';
import { Button } from '../ui/button';
import { NavigationSheet, useNavigation } from './NavigationProvider';

export const billingViews = ['setup', 'overview', 'catalog', 'subscriptions', 'invoices', 'payments', 'deliveries', 'settings', 'advanced'] as const;
export type BillingView = typeof billingViews[number];
const labels: Record<BillingView, string> = { setup: 'Setup', overview: 'Overview', catalog: 'Catalog', subscriptions: 'Subscriptions', invoices: 'Invoices', payments: 'Payments', deliveries: 'Messages / receipts', settings: 'Business settings', advanced: 'Advanced' };

export function BillingSectionNavigation({ view, onNavigate }: { view: BillingView; onNavigate: (view: BillingView) => void }) {
  const navigation = useNavigation();
  const labelID = useId();
  if (!navigation.compact) return <nav aria-label="Business billing sections" className="flex min-w-0 flex-[2] flex-wrap items-center justify-end gap-2">
    {billingViews.map(item => <Button key={item} size="sm" variant={view === item ? 'default' : 'outline'} aria-current={view === item ? 'page' : undefined} onClick={() => onNavigate(item)}>{labels[item]}</Button>)}
  </nav>;
  return <div className="w-full min-w-0 sm:w-auto">
    <Button variant="outline" size="sm" className="h-11 w-full justify-between gap-3 lg:h-8" aria-label="Choose billing section" aria-describedby={labelID} aria-haspopup="dialog" aria-expanded={navigation.overlay === 'billing'} data-navigation-trigger onClick={() => navigation.openOverlay('billing')}>
      <span id={labelID} className="min-w-0 truncate">{labels[view]}</span><ChevronDown className="size-4 shrink-0" />
    </Button>
    <NavigationSheet kind="billing" title="Billing sections">
      <nav aria-label="Business billing sections" className="min-h-0 overflow-y-auto overscroll-contain">
        {billingViews.map(item => <Button key={item} variant="ghost" className="min-h-12 w-full justify-between px-3 text-left aria-[current=page]:bg-muted" aria-current={view === item ? 'page' : undefined} onClick={() => onNavigate(item)}>{labels[item]}{view === item && <Check className="size-4" />}</Button>)}
      </nav>
    </NavigationSheet>
  </div>;
}
