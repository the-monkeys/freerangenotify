import React, { useEffect, useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { startScopedSSE } from '../lib/scoped-sse-connection';
import { Bell } from 'lucide-react';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuTrigger,
} from './ui/dropdown-menu';
import { adminAPI, buildApiUrl } from '../services/api';
import type { DashboardNotification } from '../types';

interface NotificationBellProps {
    isAuthenticated: boolean;
}

export const NotificationBell: React.FC<NotificationBellProps> = ({ isAuthenticated }) => {
    const navigate = useNavigate();
    const [unreadCount, setUnreadCount] = useState(0);
    const [notifications, setNotifications] = useState<DashboardNotification[]>([]);
    const [open, setOpen] = useState(false);
    const fetchUnreadCount = useCallback(async () => {
        if (!isAuthenticated) return;
        try {
            const count = await adminAPI.getUnreadCount();
            setUnreadCount(count);
        } catch {
            // Ignore - user may not be fully authenticated
        }
    }, [isAuthenticated]);

    const fetchNotifications = useCallback(async () => {
        if (!isAuthenticated) return;
        try {
            const { notifications: list } = await adminAPI.listNotifications(20, 0);
            setNotifications(list);
        } catch {
            // Ignore
        }
    }, [isAuthenticated]);

    useEffect(() => {
        if (!isAuthenticated) return;

        // Count after subscription so a delivery during setup cannot be missed.
        // Slow or offline streams must not leave the badge empty indefinitely.
        const fallback = setTimeout(fetchUnreadCount, 1000);
        const refresh = () => {
            clearTimeout(fallback);
            void fetchUnreadCount();
        };
        const onVisibilityChange = () => {
            if (document.visibilityState === 'visible') refresh();
        };
        document.addEventListener('visibilitychange', onVisibilityChange);
        const disconnect = startScopedSSE({
            getToken: () => adminAPI.createDashboardSSEToken(),
            urlForToken: token => buildApiUrl(`/sse?sse_token=${encodeURIComponent(token)}`),
            onConnected: refresh,
            onNotification: () => {
                refresh();
                void fetchNotifications();
            },
            streamRetryMs: 5000,
            tokenRetryMs: 10000,
        });
        return () => {
            disconnect();
            clearTimeout(fallback);
            document.removeEventListener('visibilitychange', onVisibilityChange);
        };
    }, [isAuthenticated, fetchUnreadCount, fetchNotifications]);

    // Fetch notifications when dropdown opens
    useEffect(() => {
        if (open) fetchNotifications();
    }, [open, fetchNotifications]);

    const handleMarkRead = async (ids: string[]) => {
        try {
            await adminAPI.markNotificationsRead(ids);
            setUnreadCount((c) => Math.max(0, c - ids.length));
            setNotifications((prev) =>
                prev.map((n) => (ids.includes(n.id) ? { ...n, read_at: new Date().toISOString() } : n))
            );
        } catch {
            // Ignore
        }
    };

    const handleNotificationClick = (n: DashboardNotification) => {
        if (!n.read_at) handleMarkRead([n.id]);
        if (n.category === 'org_invite' && n.data?.tenant_id) {
            navigate(`/tenants/${n.data.tenant_id}`);
        }
        setOpen(false);
    };

    if (!isAuthenticated) return null;

    return (
        <DropdownMenu open={open} onOpenChange={setOpen}>
            <DropdownMenuTrigger asChild>
                <button
                    className="relative inline-flex items-center justify-center size-11 lg:size-8 rounded-md text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
                    aria-label="Notifications"
                >
                    <Bell className="h-5 w-5" />
                    {unreadCount > 0 && (
                        <span className="absolute -top-0.5 -right-0.5 h-4 min-w-4 flex items-center justify-center rounded-full bg-primary text-primary-foreground text-xs px-1">
                            {unreadCount > 99 ? '99+' : unreadCount}
                        </span>
                    )}
                </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" collisionPadding={8} className="w-80 max-w-[calc(100vw-2rem)] max-h-[min(24rem,80vh,var(--radix-dropdown-menu-content-available-height))] overflow-y-auto">
                <div className="px-2 py-2 border-b border-border">
                    <h3 className="text-sm font-medium">Notifications</h3>
                </div>
                {notifications.length === 0 ? (
                    <div className="px-4 py-8 text-center text-sm text-muted-foreground">
                        No notifications yet
                    </div>
                ) : (
                    <div className="py-1">
                        {notifications.map((n) => (
                            <button
                                key={n.id}
                                onClick={() => handleNotificationClick(n)}
                                className={`w-full text-left px-3 py-2 hover:bg-muted transition-colors ${!n.read_at ? 'bg-muted/50' : ''}`}
                            >
                                <p className="text-sm font-medium truncate">{n.title}</p>
                                <p className="text-xs text-muted-foreground line-clamp-2 mt-0.5">{n.body}</p>
                                <p className="text-xs text-muted-foreground mt-1">
                                    {new Date(n.created_at).toLocaleDateString(undefined, {
                                        month: 'short',
                                        day: 'numeric',
                                        hour: '2-digit',
                                        minute: '2-digit',
                                    })}
                                </p>
                            </button>
                        ))}
                    </div>
                )}
            </DropdownMenuContent>
        </DropdownMenu>
    );
};
