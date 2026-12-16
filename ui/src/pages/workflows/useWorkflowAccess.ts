import { useAuth } from '../../contexts/AuthContext';
import { useApiQuery } from '../../hooks/use-api-query';
import { applicationsAPI } from '../../services/api';

// Never use another app's role while switching scopes or waiting for a fresh read.
export function useWorkflowAccess(appId?: string | null) {
    const { user } = useAuth();
    const { data, loading } = useApiQuery(
        () => applicationsAPI.get(appId!),
        [appId, user?.user_id],
        { enabled: !!appId && !!user },
    );
    const app = appId && data?.app_id === appId ? data : undefined;
    const role = app?.role;
    const canWrite = !!user && !loading && (role === 'owner' || role === 'admin' || role === 'editor'
        || (!role && !!user.user_id && app?.admin_user_id === user.user_id));
    return { app, loading, canWrite };
}
