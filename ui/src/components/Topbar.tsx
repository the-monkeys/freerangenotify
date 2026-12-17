import React from 'react';
import { useLocation } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { ChevronRight, RefreshCcw, Menu } from 'lucide-react';
import { NotificationBell } from './NotificationBell';
import { Button } from './ui/button';
import { getDocLabelForPath } from '../config/docsNav';
import { GuardedLink, useNavigation } from './navigation/NavigationProvider';
import { useAppNavOptional } from '../contexts/AppNavContext';
import { ApplicationSwitcher } from './navigation/ApplicationSwitcher';

function useBreadcrumb(): { label: string; segments: { label: string; path?: string }[] } {
    const location = useLocation();
    const path = location.pathname;

    if (path === '/dashboard') {
        return { label: 'Dashboard', segments: [{ label: 'Dashboard' }] };
    }
    if (path === '/apps') {
        return { label: 'Applications', segments: [{ label: 'Applications' }] };
    }
    if (path.startsWith('/apps/')) {
        return {
            label: 'Application',
            segments: [
                { label: 'Applications', path: '/apps' },
                { label: 'Application' },
            ],
        };
    }
    if (path === '/tenants') {
        return { label: 'Organizations', segments: [{ label: 'Organizations' }] };
    }
    if (path.startsWith('/tenants/')) {
        return {
            label: 'Organization',
            segments: [
                { label: 'Organizations', path: '/tenants' },
                { label: 'Organization' },
            ],
        };
    }
    if (path.startsWith('/docs')) {
        const pageLabel = getDocLabelForPath(path);
        return {
            label: pageLabel,
            segments: [
                { label: 'Documentation', path: '/docs/getting-started' },
                { label: pageLabel },
            ],
        };
    }
    return { label: 'Home', segments: [{ label: 'Home' }] };
}

const Topbar: React.FC = () => {
    const { user } = useAuth();
    const navigation = useNavigation();
    const appNav = useAppNavOptional();
    const { segments } = useBreadcrumb();
    const isAppDetailRoute = !!navigation.appID;
    const activeAppName = appNav?.appId === navigation.appID ? appNav?.appName || 'Application' : 'Application';

    return (
        <header className="sticky top-0 z-40 h-14 shrink-0 border-b border-border/70 bg-background/95 px-4 backdrop-blur supports-backdrop-filter:bg-background/85">
            <div className="mx-auto flex h-full w-full max-w-7xl items-center justify-between">
                <div className="flex min-w-0 items-center gap-3">
                    {navigation.compact && !navigation.appID && <Button type="button" variant="ghost" className="size-11 shrink-0" data-navigation-trigger aria-label="Open navigation" aria-expanded={navigation.overlay === 'workspace'} onClick={() => navigation.openOverlay('workspace')}><Menu className="size-5" /></Button>}

                    {navigation.compact && navigation.appID ? <ApplicationSwitcher name={activeAppName} /> : <nav className="flex min-w-0 flex-wrap items-center gap-1 text-sm" aria-label="Breadcrumb">
                        {segments.map((segment, i) => {
                            const displayLabel = !segment.path && isAppDetailRoute
                                ? (activeAppName || 'Application')
                                : segment.label;

                            return (
                            <React.Fragment key={i}>
                                {i > 0 && <ChevronRight className="h-3.5 w-3.5 text-muted-foreground" />}
                                {segment.path ? (
                                    <GuardedLink
                                        to={segment.path}
                                        className="text-muted-foreground transition-colors hover:text-foreground"
                                    >
                                        {segment.label}
                                    </GuardedLink>
                                ) : (
                                    isAppDetailRoute ? <ApplicationSwitcher name={displayLabel} /> : <span className="text-foreground font-medium">{displayLabel}</span>
                                )}
                            </React.Fragment>
                            );
                        })}
                    </nav>}
                </div>

                <div className="flex shrink-0 items-center gap-2">
                    <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        onClick={() => window.location.reload()}
                        aria-label="Refresh page"
                        title="Refresh"
                        className="text-muted-foreground"
                    >
                        <RefreshCcw className="h-4 w-4" />
                    </Button>
                    <NotificationBell key={user?.user_id} isAuthenticated={!!user} />
                </div>
            </div>
        </header>
    );
};

export default Topbar;
