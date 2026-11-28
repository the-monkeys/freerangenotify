import { createContext, useCallback, useContext, useEffect, useRef, type ComponentProps, type ReactNode } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import { useSidebar } from '../ui/sidebar';
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '../ui/sheet';
import type { TabId } from '../../config/appDetailNav';

type Overlay = 'workspace' | 'applications' | 'billing';
type Navigation = {
  appID: string | null; compact: boolean; more: boolean; overlay: Overlay | null;
  tabHref: (tab: TabId) => string; moreHref: string;
  navigateTo: (href: string, options?: { replace?: boolean }) => boolean;
  openOverlay: (overlay: Overlay) => void; closeOverlay: () => void;
  openWorkspace: () => void; restoreFocus: () => void;
};
const Context = createContext<Navigation | null>(null);
const hrefWithoutSheet = (pathname: string, search: string) => {
  const params = new URLSearchParams(search); params.delete('nav');
  return pathname + (params.size ? `?${params}` : '');
};

function NavigationState({ children }: { children: ReactNode }) {
  const location = useLocation(), navigate = useNavigate();
  const { isMobile: compact, setOpen } = useSidebar();
  const appID = location.pathname.match(/^\/apps\/([^/]+)/)?.[1] ?? null;
  const params = new URLSearchParams(location.search);
  const candidate = params.get('nav');
  const overlay: Overlay | null = candidate === 'workspace' && !appID ? 'workspace'
    : candidate === 'applications' && appID ? 'applications'
    : candidate === 'billing' && appID && params.get('tab') === 'biz-billing' ? 'billing' : null;
  const more = !!appID && params.get('menu') === 'more';
  const opener = useRef<HTMLElement | null>(null);
  const closed = useRef(''), lastTarget = useRef('');
  useEffect(() => { closed.current = ''; lastTarget.current = ''; }, [location.key]);

  const closeOverlay = useCallback(() => {
    if (!overlay || closed.current === location.key) return;
    closed.current = location.key;
    if (location.state?.frnNavigationSheet) navigate(-1);
    else navigate(hrefWithoutSheet(location.pathname, location.search), { replace: true });
  }, [overlay, location, navigate]);

  const navigateTo = useCallback((href: string, options?: { replace?: boolean }) => {
    const current = location.pathname + location.search;
    if (href === current || href === lastTarget.current) return true;
    const underlying = new URLSearchParams(location.search); underlying.delete('nav'); underlying.delete('menu');
    const underlyingHref = location.pathname + (underlying.size ? `?${underlying}` : '');
    const destination = new URL(href, window.location.origin);
    const destinationParams = new URLSearchParams(destination.search); destinationParams.delete('nav'); destinationParams.delete('menu');
    const destinationHref = destination.pathname + (destinationParams.size ? `?${destinationParams}` : '');
    if (destinationHref !== underlyingHref && !window.dispatchEvent(new Event('billing:before-navigate', { cancelable: true })) &&
      !window.confirm('Discard unsaved billing changes?')) return false;
    if (overlay && href === hrefWithoutSheet(location.pathname, location.search)) { closeOverlay(); return true; }
    lastTarget.current = href;
    navigate(href, { replace: options?.replace ?? !!overlay });
    return true;
  }, [location, navigate, overlay, closeOverlay]);

  const openOverlay = useCallback((kind: Overlay) => {
    if (overlay === kind) return;
    opener.current = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const next = new URLSearchParams(location.search); next.set('nav', kind);
    navigate(`${location.pathname}?${next}`, { replace: !!overlay, state: { frnNavigationSheet: true } });
  }, [overlay, location, navigate]);

  useEffect(() => {
    const key = (event: KeyboardEvent) => {
      if (compact && (event.ctrlKey || event.metaKey) && event.key === 'b') {
        event.preventDefault(); event.stopImmediatePropagation();
        if (overlay) closeOverlay();
        else if (appID) {
          const next = new URLSearchParams(location.search); next.delete('nav');
          if (more) next.delete('menu'); else next.set('menu', 'more');
          navigateTo(`${location.pathname}?${next}`, { replace: more });
        } else openOverlay('workspace');
      }
    };
    window.addEventListener('keydown', key, true);
    return () => window.removeEventListener('keydown', key, true);
  }, [compact, appID, overlay, openOverlay, closeOverlay, location, more, navigateTo]);

  const tabHref = (tab: TabId) => {
    const next = new URLSearchParams(location.search);
    next.delete('nav'); next.delete('menu'); next.set('tab', tab);
    return `/apps/${appID}?${next}`;
  };
  const moreParams = new URLSearchParams(location.search); moreParams.delete('nav'); moreParams.set('menu', 'more');
  const value: Navigation = {
    appID, compact, more, overlay, tabHref, moreHref: `${location.pathname}?${moreParams}`,
    navigateTo, openOverlay, closeOverlay,
    openWorkspace: () => {
      if (navigateTo(compact ? '/apps?nav=workspace' : '/apps')) setOpen(true);
    },
    restoreFocus: () => {
      const target = opener.current?.isConnected ? opener.current : document.querySelector<HTMLElement>('[data-navigation-trigger]');
      target?.focus();
    },
  };
  return <Context.Provider value={value}>{children}</Context.Provider>;
}

export function NavigationProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth();
  return <NavigationState key={user?.user_id ?? 'public'}>{children}</NavigationState>;
}
export function useNavigation() {
  const value = useContext(Context);
  if (!value) throw new Error('NavigationProvider is required');
  return value;
}
export function GuardedLink({ to, onClick, ...props }: Omit<ComponentProps<typeof Link>, 'to'> & { to: string }) {
  const navigation = useNavigation();
  return <Link {...props} to={to} onClick={event => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || props.target === '_blank') { onClick?.(event); return; }
    event.preventDefault();
    if (navigation.navigateTo(to)) onClick?.(event);
  }} />;
}
export function NavigationSheet({ kind, title, children }: { kind: Overlay; title: string; children: ReactNode }) {
  const navigation = useNavigation();
  return <Sheet open={navigation.overlay === kind} onOpenChange={open => { if (!open) navigation.closeOverlay(); }}>
    <SheetContent side={kind === 'workspace' ? 'left' : 'bottom'} showCloseButton={kind !== 'workspace'}
      className={kind === 'workspace' ? 'w-72 max-w-[calc(100vw-24px)] p-0' : 'max-h-[85dvh] rounded-t-2xl p-4 pb-[max(1rem,env(safe-area-inset-bottom))] [&_[data-slot=sheet-close]]:size-11'}
      onCloseAutoFocus={event => { event.preventDefault(); navigation.restoreFocus(); }}>
      <SheetHeader className={kind === 'workspace' ? 'sr-only' : 'shrink-0 pr-12'}><SheetTitle>{title}</SheetTitle><SheetDescription className="sr-only">Choose a destination. Close to return to your current page.</SheetDescription></SheetHeader>
      {children}
    </SheetContent>
  </Sheet>;
}
