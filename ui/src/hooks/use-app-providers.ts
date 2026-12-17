import { useCallback, useMemo } from 'react';
import { providersAPI } from '../services/api';
import type { CustomProvider } from '../types';
import { useApiQuery } from './use-api-query';

/**
 * Single source of truth for an app's registered custom providers.
 *
 * Both the Providers tab (`AppProviders`) and the parent app shell
 * (`AppDetail`, which feeds the Quick Send + Templates tabs) read through
 * this hook so they share the same cache entry. When the Providers tab
 * mutates the list (register / remove / rotate) and calls `refetch`, the
 * shared cache is updated and the subscriber in `useApiQuery` notifies
 * every other consumer — no prop drilling, no manual cross-component
 * refresh, no stale dropdown after deletion.
 *
 * The cache key is `app-providers-${appId}` and is intentionally stable so
 * the matching `mutateApiQueryCache` call from anywhere in the app will
 * propagate to all subscribers.
 */
export function useAppProviders(
    appId: string | undefined,
    view: 'providers' | 'templates' | 'notifications' | null = 'providers',
) {
    // An idle shell can receive cache updates after edits without making a request.
    // Changing consumers revalidates the same scoped cache once per tab entry.
    const enabled = !!appId && view !== null;
    const fetcher = useCallback(
        async () => ({ appId, providers: appId ? await providersAPI.list(appId) : [] }),
        [appId],
    );

    const query = useApiQuery<{ appId: string | undefined; providers: CustomProvider[] }>(
        fetcher,
        [appId, view],
        {
            enabled,
            cacheKey: appId ? `app-providers-${appId}` : undefined,
        },
    );
    // useApiQuery can retain previous data while a new key loads. Bind rows to
    // the application that fetched them before exposing names or destinations.
    const providers = query.data && appId && query.data.appId === appId ? query.data.providers : undefined;

    // Derived map keyed by provider name → URL. Used by Quick Send /
    // Templates dropdowns. Recomputed only when `providers` changes, so
    // consumers don't re-render on unrelated state churn.
    const webhooks = useMemo<Record<string, string>>(() => {
        const map: Record<string, string> = Object.create(null);
        for (const p of providers ?? []) {
            if (p.channel === 'webhook' && p.active) {
                map[p.name] = p.webhook_url;
            }
        }
        return map;
    }, [providers]);

    return {
        providers,
        webhooks,
        loading: enabled && (query.loading || (query.data?.appId !== appId && !query.error)),
        error: query.error,
        refetch: query.refetch,
    };
}
