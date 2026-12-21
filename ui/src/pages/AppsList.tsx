import React, { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { applicationsAPI, tenantsAPI } from '../services/api';
import type {  CreateApplicationRequest, Tenant } from '../types';
import { Button } from '../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Input } from '../components/ui/input';
import { Label } from '../components/ui/label';
import { Badge } from '../components/ui/badge';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select';
import { Spinner } from '../components/ui/spinner';
import { toast } from 'sonner';
import { extractErrorMessage } from '../lib/utils';
import { isAxiosError } from 'axios';
import { useAuth } from '../contexts/AuthContext';
import { clearApplicationCreation, readApplicationCreation, saveApplicationCreation, type PendingApplicationCreation } from '../lib/applicationCreation';

import { useApps } from '../contexts/AppsContext';

const AppsListContent: React.FC<{ ownerID: string }> = ({ ownerID }) => {
  const { apps, loading, loadFailed, refreshApps } = useApps();
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [pending, setPending] = useState<PendingApplicationCreation | null>(() => readApplicationCreation(ownerID));
  const [showForm, setShowForm] = useState(pending !== null);
  const submitting = useRef(false);
  const [creating, setCreating] = useState(false);
  const [formData, setFormData] = useState<CreateApplicationRequest>(pending?.payload ?? {
    app_name: '',
    description: '',
  });

  useEffect(() => {
    if (showForm) {
      tenantsAPI.list().then((d) => setTenants(Array.isArray(d) ? d : [])).catch(() => setTenants([]));
    }
  }, [showForm]);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (submitting.current) return;
    submitting.current = true;
    setCreating(true);
    let operation: PendingApplicationCreation | undefined;
    try {
      // Retain the same intent on a failed/uncertain response so retrying
      // cannot create another application after a lost acknowledgement.
      operation = pending ?? { key: crypto.randomUUID(), payload: {
        app_name: formData.app_name,
        description: formData.description,
        tenant_id: formData.tenant_id,
      } };
      if (!pending) {
        saveApplicationCreation(ownerID, operation);
        setPending(operation);
      }
      await applicationsAPI.create(operation.payload, operation.key);
      clearApplicationCreation(ownerID, operation.key);
      setPending(null);
      setFormData({ app_name: '', description: '' });
      setShowForm(false);
      refreshApps();
    } catch (error) {
      submitting.current = false;
      // Validation/access rejects before any write. Unknown outcomes keep their
      // original payload/key, including across navigation or a page refresh.
      if (operation && isAxiosError(error) && [400, 403].includes(error.response?.status ?? 0)) {
        clearApplicationCreation(ownerID, operation.key);
        setPending(null);
      }
      toast.error(extractErrorMessage(error as Error, 'Failed to create application'));
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <div className="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-3 mb-6">
        <div>
          <h1 className="text-xl sm:text-2xl font-semibold text-foreground">Applications</h1>
          <p className="text-muted-foreground mt-1 text-sm">Manage your notification applications and API keys</p>
        </div>
        <Button
          onClick={() => {
            if (showForm && (submitting.current || pending)) return;
            // Only an explicit new form starts another creation operation.
            if (!showForm) submitting.current = false;
            setShowForm(!showForm);
          }}
          disabled={creating || (showForm && pending !== null)}
          variant={showForm ? "outline" : "default"}
        >
          {showForm ? 'Cancel' : '+ New Application'}
        </Button>
      </div>

      {showForm && (
        <Card className="mb-6 border-t-2 border-t-border">
          <CardHeader>
            <CardTitle className="text-lg">Create New Application</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreate}>
              {pending && !creating && <p role="status" className="mb-4 text-sm text-muted-foreground">Your last request may already have completed. Retry to recover the same application. Its details are kept unchanged to prevent duplicates.</p>}
              <fieldset disabled={creating || pending !== null} className="min-w-0">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label htmlFor="app_name">Application Name</Label>
                    <Input
                      id="app_name"
                      type="text"
                      required
                      value={formData.app_name}
                      onChange={(e) => setFormData({ ...formData, app_name: e.target.value })}
                      placeholder="My Awesome App"
                    />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="description">Description</Label>
                    <Input
                      id="description"
                      type="text"
                      value={formData.description || ''}
                      onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                      placeholder="Short description..."
                    />
                  </div>
                  {tenants.length > 0 && (
                    <div className="space-y-2 md:col-span-2">
                      <Label htmlFor="tenant_id">Organization (optional)</Label>
                      <Select
                        value={formData.tenant_id || 'none'}
                        onValueChange={(v) => setFormData({ ...formData, tenant_id: v === 'none' ? undefined : v })}
                      >
                        <SelectTrigger>
                          <SelectValue placeholder="Personal workspace" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="none">Personal workspace</SelectItem>
                          {(tenants ?? []).map((t) => (
                            <SelectItem key={t.id} value={t.id}>{t.name}</SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>
                  )}
                </div>
              </fieldset>
              <div className="flex justify-end mt-6">
                <Button type="submit" disabled={creating}>
                  {creating ? 'Creating application…' : pending ? 'Retry creation' : 'Create Application'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {loading ? (
        <div role="status" className="flex justify-center items-center gap-2 py-12 text-sm">
          <Spinner aria-hidden="true" />
          Loading applications...
        </div>
      ) : loadFailed ? (
        <div role="alert" className="flex flex-col items-center gap-3 py-12 text-center text-sm">
          <p>We could not load your applications. Check your connection and try again.</p>
          <Button type="button" variant="outline" className="min-h-11" onClick={() => void refreshApps()}>
            Try again
          </Button>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {(apps ?? []).map((app) => (
            <Link
              key={app.app_id}
              to={`/apps/${app.app_id}`}
              aria-label={app.app_name}
              className="min-w-0 rounded-xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
            >
              <Card className="h-full hover:shadow-sm transition-shadow">
                <CardContent className="pt-6">
                  <div className="flex justify-between items-start gap-2 mb-2">
                    <h4 className="min-w-0 [overflow-wrap:anywhere] text-base font-semibold text-foreground">{app.app_name}</h4>
                    <Badge variant="outline" className="text-xs text-muted-foreground">ACTIVE</Badge>
                  </div>
                  <p className="text-muted-foreground [overflow-wrap:anywhere] text-sm mb-6 min-h-10">
                    {app.description || 'No description provided.'}
                  </p>

                  <div className="flex justify-between items-center border-t border-border pt-3">
                    <span className="text-xs text-muted-foreground">ID: {app.app_id.substring(0, 8)}...</span>
                    <span className="text-accent font-semibold text-xs">Details &rarr;</span>
                  </div>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      )}

      {!loading && !loadFailed && apps.length === 0 && (
        <div className="text-center mt-20 text-muted-foreground">
          <div className="text-5xl mb-4">📦</div>
          <h2 className="text-xl font-semibold mb-2">No applications yet</h2>
          <p className="text-sm">Create your first application to get started.</p>
        </div>
      )}
    </div>
  );
};

export default function AppsList() {
  const { user } = useAuth();
  const ownerID = user?.user_id ?? '';
  return <AppsListContent key={ownerID} ownerID={ownerID} />;
}
