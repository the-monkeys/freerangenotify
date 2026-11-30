import { createContext, useCallback, useContext, useRef, type ReactNode } from 'react';
import { useBlocker, useNavigate, type BlockerFunction, type Location, type NavigateOptions } from 'react-router-dom';

type Navigate = (href: string, options?: NavigateOptions) => boolean;
const Context = createContext<Navigate | null>(null);

function pageIdentity(location: Pick<Location, 'pathname' | 'search'>) {
  const params = new URLSearchParams(location.search);
  params.delete('nav'); params.delete('menu'); params.sort();
  return location.pathname + (params.size ? `?${params}` : '');
}

// A single router-level blocker also covers Back, command shortcuts and plain links.
export function BillingRouteGuard({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  const decision = useRef(true);
  useBlocker(useCallback<BlockerFunction>(({ currentLocation, nextLocation }) => {
    let allowed = true;
    if (pageIdentity(currentLocation) !== pageIdentity(nextLocation)) {
      const billingClean = window.dispatchEvent(new Event('billing:before-navigate', { cancelable: true }));
      const applicationClean = window.dispatchEvent(new CustomEvent('application:before-navigate', {
        cancelable: true, detail: { nextPath: nextLocation.pathname },
      }));
      allowed = (billingClean && applicationClean) || window.confirm(
        applicationClean ? 'Discard unsaved billing changes?' : billingClean ? 'Discard unsaved application changes?' : 'Discard unsaved changes?',
      );
    }
    decision.current = allowed;
    return !allowed;
  }, []));
  const navigateGuarded = useCallback<Navigate>((href, options) => {
    decision.current = true;
    // React Router evaluates its blocker synchronously before starting navigation.
    void navigate(href, options);
    return decision.current;
  }, [navigate]);
  return <Context.Provider value={navigateGuarded}>{children}</Context.Provider>;
}

export function useBillingRouteNavigate() {
  const navigate = useContext(Context);
  if (!navigate) throw new Error('BillingRouteGuard is required');
  return navigate;
}
