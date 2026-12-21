import React, { useEffect, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { Sun, Moon, SidebarOpen, SidebarClose, X, CreditCard } from 'lucide-react';
import { useTheme } from '../contexts/ThemeContext';
import UserMenu from './UserMenu';
import ChangePasswordDialog from './ChangePasswordDialog';
import DeleteAccountDialog from './DeleteAccountDialog';
import VerifyPhoneDialog from './VerifyPhoneDialog';
import {
    Sidebar as AppSidebar,
    SidebarContent,
    SidebarFooter,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    useSidebar,
} from './ui/sidebar';
import { Logo } from './ui/logo';
import { Button } from './ui/button';
import { useBillingState } from '../hooks/use-billing-state';
import { availableCredits, isCreditAmount } from '../lib/billingAvailability';
import MainSidebarNav from './sidebar/MainSidebarNav';
import AppDetailSidebarNav from './sidebar/AppDetailSidebarNav';
import DocsSidebarNav from './sidebar/DocsSidebarNav';
import { GuardedLink as Link, NavigationSheet, useNavigation } from './navigation/NavigationProvider';

const SidebarNav: React.FC = () => {
    const location = useLocation();
    const { user, logout } = useAuth();
    const navigate = useNavigate();
    const { theme, toggleTheme } = useTheme();
    const { state, toggleSidebar, isMobile } = useSidebar();
    const navigation = useNavigation();
    const [changePasswordOpen, setChangePasswordOpen] = useState(false);
    const [deleteAccountOpen, setDeleteAccountOpen] = useState(false);
    const [verifyPhoneOpen, setVerifyPhoneOpen] = useState(false);
    const { usage: billingUsage, billingEnabled, refetch: refreshBilling } = useBillingState();

    const pathname = location.pathname;
    const isDocs = pathname.startsWith('/docs');
    const appMatch = pathname.match(/^\/apps\/([^/]+)/);
    const appId = appMatch?.[1] ?? null;
    const isAppDrilldown = !!appId && appId !== 'apps';
    const creditsAvailable = availableCredits(billingUsage, billingEnabled);

    useEffect(() => {
        if (!user?.user_id) return;
        const timer = window.setInterval(() => {
            void refreshBilling();
        }, 60_000);
        return () => window.clearInterval(timer);
    }, [refreshBilling, user?.user_id]);

    const handleLogout = async () => {
        await logout();
        navigate('/login', { replace: true });
    };

    const handleDeleted = async () => {
        await logout();
        navigate('/register', { replace: true });
    };

    const collapsed = state === 'collapsed' && !isMobile;

    return (
        <>
            <SidebarHeader className={`flex flex-row items-center justify-between ${collapsed ? 'p-0.5' : 'p-4'} ${navigation.compact ? 'sticky top-0 z-10 bg-sidebar' : ''}`}>
                {collapsed ? <Button type="button" variant="ghost" className="size-11 shrink-0" onClick={toggleSidebar} aria-label="Expand sidebar"><SidebarOpen className="size-5" /></Button> : <>
                <Link
                    to="/"
                    className="group flex flex-1 items-center gap-2.5 rounded-lg no-underline transition-colors group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:px-0"
                >
                    <div className="relative size-5">
                        <Logo className="size-5" />
                    </div>
                    <span className="text-sm font-semibold tracking-tight text-sidebar-foreground group-data-[collapsible=icon]:hidden">
                        FreeRange <span className="font-normal text-muted-foreground">Notify</span>
                    </span>
                </Link>
                <Button
                    type="button"
                    variant="ghost"
                    onClick={isMobile ? navigation.closeOverlay : toggleSidebar}
                    className="size-11 shrink-0 rounded transition-colors hover:bg-sidebar-accent/50"
                    aria-label={isMobile ? 'Close navigation' : 'Collapse sidebar'}
                >
                    {isMobile ? <X className="size-5" /> : <SidebarClose className="size-5 dark:text-white text-accent" />}
                </Button>
                </>}
            </SidebarHeader>

            <SidebarContent className={navigation.compact ? 'flex-none overflow-visible' : 'overflow-hidden'}>
                {isDocs ? (
                    <DocsSidebarNav />
                ) : isAppDrilldown && appId ? (
                    <AppDetailSidebarNav appId={appId} />
                ) : (
                    <MainSidebarNav />
                )}
            </SidebarContent>

            <SidebarFooter className={navigation.compact ? 'mt-auto' : ''}>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton asChild isActive={pathname === '/billing'} className="h-9 gap-3 px-3" tooltip="Billing & Licensing">
                            <Link to="/billing" aria-label="Billing & Licensing" aria-current={pathname === '/billing' ? 'page' : undefined}>
                                <CreditCard className="h-4 w-4" />
                                <span className="group-data-[collapsible=icon]:hidden">Billing &amp; Licensing</span>
                            </Link>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                    <SidebarMenuItem>
                        <SidebarMenuButton onClick={toggleTheme} className="flex h-9 w-full items-center gap-3 rounded-lg px-3 text-sm text-sidebar-foreground transition-colors hover:bg-sidebar-accent/50 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:px-0">
                            {theme === 'light' ? <Moon className="h-4 w-4" /> : <Sun className="h-4 w-4" />}
                            <span className="group-data-[collapsible=icon]:hidden">
                                {theme === 'light' ? 'Dark Mode' : 'Light Mode'}
                            </span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>

                <div className="mt-2 rounded-lg border border-border/70 bg-sidebar-accent/20 p-3 text-xs group-data-[collapsible=icon]:hidden">
                    <p className="text-muted-foreground">Current available credits</p>
                    <p className="mt-1 text-sm font-semibold text-sidebar-foreground">
                        {billingEnabled === false ? 'Billing disabled'
                            : billingUsage?.billing_model === 'legacy' ? 'Legacy billing'
                            : creditsAvailable !== null ? `${creditsAvailable.toLocaleString()}${isCreditAmount(billingUsage?.credits_total) ? ` / ${billingUsage.credits_total.toLocaleString()}` : ''}` : 'Unavailable'}
                    </p>
                    {billingUsage && creditsAvailable !== null && (
                        <p className="mt-1 text-[11px] text-muted-foreground">
                            {isCreditAmount(billingUsage.usage_percent) ? `${billingUsage.usage_percent.toFixed(1)}% used` : ''}
                            {isCreditAmount(billingUsage.credits_reserved) && billingUsage.credits_reserved > 0 ? ` · ${billingUsage.credits_reserved.toLocaleString()} reserved` : ''}
                        </p>
                    )}
                </div>

                <div className="pt-1">
                    <UserMenu
                        user={{ full_name: user?.full_name, email: user?.email, phone_verified: user?.phone_verified }}
                        onChangePassword={() => setChangePasswordOpen(true)}
                        onDeleteProfile={() => setDeleteAccountOpen(true)}
                        onVerifyPhone={() => setVerifyPhoneOpen(true)}
                        onLogout={handleLogout}
                    />
                </div>

                <ChangePasswordDialog
                    open={changePasswordOpen}
                    onOpenChange={setChangePasswordOpen}
                />

                <DeleteAccountDialog
                    open={deleteAccountOpen}
                    onOpenChange={setDeleteAccountOpen}
                    userEmail={user?.email}
                    onDeleted={handleDeleted}
                />

                <VerifyPhoneDialog
                    open={verifyPhoneOpen}
                    onOpenChange={setVerifyPhoneOpen}
                />
            </SidebarFooter>
        </>
    );
};

const Sidebar: React.FC = () => {
    const navigation = useNavigation();
    if (navigation.compact) return navigation.appID ? null : <NavigationSheet kind="workspace" title="Workspace navigation"><div className="min-h-0 flex-1 overflow-x-hidden overflow-y-auto overscroll-contain bg-sidebar pb-[env(safe-area-inset-bottom)]"><div className="flex min-h-full flex-col"><SidebarNav /></div></div></NavigationSheet>;
    return (
        <AppSidebar side="left" variant="sidebar" collapsible="icon" className="">
            <div className="flex h-full flex-col bg-sidebar">
                <SidebarNav />
            </div>
        </AppSidebar>
    );
};

export default Sidebar;
