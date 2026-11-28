import { useEffect, useRef, useState } from 'react';
import { Check, ChevronDown } from 'lucide-react';
import { Button } from '../ui/button';
import { NavigationSheet, useNavigation } from './NavigationProvider';

export const billingViews = ['setup', 'overview', 'catalog', 'subscriptions', 'invoices', 'payments', 'deliveries', 'settings', 'advanced'] as const;
export type BillingView = typeof billingViews[number];
const labels: Record<BillingView, string> = { setup: 'Setup', overview: 'Overview', catalog: 'Catalog', subscriptions: 'Subscriptions', invoices: 'Invoices', payments: 'Payments', deliveries: 'Messages / receipts', settings: 'Business settings', advanced: 'Advanced' };

export function BillingSectionNavigation({ view, onNavigate }: { view: BillingView; onNavigate: (view: BillingView) => void }) {
  const navigation = useNavigation();
  const container = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const element = container.current;
    if (!element) return;
    const observer = new ResizeObserver(entries => setWidth(entries[0].contentRect.width));
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  const picker = navigation.compact || width < 1120;
  return <div ref={container} className="sticky top-14 z-30 min-w-0 bg-background/95 py-2 backdrop-blur">
    {picker ? <Button variant="outline" className="h-12 w-full justify-between gap-3" aria-label="Choose billing section" aria-haspopup="dialog" aria-expanded={navigation.overlay === 'billing'} data-navigation-trigger onClick={() => navigation.openOverlay('billing')}>
      <span className="min-w-0 truncate"><span className="mr-2 font-normal text-muted-foreground">Billing</span>{labels[view]}</span><ChevronDown className="size-4 shrink-0" />
    </Button> : <nav aria-label="Business billing sections" className="flex border-b">
      {billingViews.map(item => <Button key={item} variant="ghost" className="min-h-11 rounded-none border-b-2 border-transparent px-3 aria-[current=page]:border-accent aria-[current=page]:text-accent" aria-current={view === item ? 'page' : undefined} onClick={() => onNavigate(item)}>{labels[item]}</Button>)}
    </nav>}
    <NavigationSheet kind="billing" title="Billing sections">
      <nav aria-label="Business billing sections" className="min-h-0 overflow-y-auto overscroll-contain">
        {billingViews.map(item => <Button key={item} variant="ghost" className="min-h-12 w-full justify-between px-3 text-left aria-[current=page]:bg-muted" aria-current={view === item ? 'page' : undefined} onClick={() => onNavigate(item)}>{labels[item]}{view === item && <Check className="size-4" />}</Button>)}
      </nav>
    </NavigationSheet>
  </div>;
}
