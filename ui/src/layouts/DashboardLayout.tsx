import React from 'react';
import { Outlet } from 'react-router-dom';
import Sidebar from '../components/Sidebar';
import Topbar from '../components/Topbar';
import { SidebarInset, SidebarProvider } from '../components/ui/sidebar';
import { AppNavProvider } from '../contexts/AppNavContext';
import { NavigationProvider, useNavigation } from '../components/navigation/NavigationProvider';
import { AppBottomNavigation, AppMoreNavigation } from '../components/navigation/AppNavigation';

function DashboardContent() {
    const navigation = useNavigation();
    return <>
        <Sidebar />
        <SidebarInset>
            <Topbar />
            <main className="flex-1 min-w-0 p-4 sm:p-6 lg:p-8"
                style={navigation.appID && navigation.compact ? { paddingBottom: 'calc(6rem + env(safe-area-inset-bottom))' } : undefined}>
                <div className="mx-auto w-full min-w-0 max-w-7xl">
                    <div hidden={navigation.more} inert={navigation.more}><Outlet /></div>
                    {navigation.more && <AppMoreNavigation key={navigation.appID} />}
                </div>
            </main>
        </SidebarInset>
        <AppBottomNavigation />
    </>;
}

const DashboardLayout: React.FC = () => {
    return (
        <AppNavProvider>
        <SidebarProvider>
            <NavigationProvider><DashboardContent /></NavigationProvider>
        </SidebarProvider>
        </AppNavProvider>
    );
};

export default DashboardLayout;
