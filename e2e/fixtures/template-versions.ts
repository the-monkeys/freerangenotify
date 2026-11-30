import type { Page } from '@playwright/test';
import { billingFixture } from '../biz-billing/fixtures';

export async function templateVersionFixture(page: Page) {
  await billingFixture(page);
  const original = { id: 'saved-v7', app_id: 'billing-a', name: 'existing_invoice', channel: 'email', locale: 'en', version: 7, status: 'active', subject: 'Invoice', description: 'Existing template', body: '<p>{{.customer_name}}</p>', variables: ['customer_name'], created_at: '2025-01-01T00:00:00Z' };
  let active = { ...original };
  const snapshots = [{ ...original }];
  const updates: string[] = [];
  const versionReads: string[] = [];
  await page.route('**/v1/templates/**', async route => {
    const path = new URL(route.request().url()).pathname.replace(/\/$/, '');
    const method = route.request().method();
    if (path === '/v1/templates' && method === 'GET') return route.fulfill({ json: { templates: [active], total: 1, limit: 20, offset: 0 } });
    if (path === '/v1/templates/billing-a/existing_invoice/versions' && method === 'POST') {
      active = { ...active, id: 'active-v8', version: 8 };
      snapshots.push({ ...active });
      return route.fulfill({ status: 201, json: active });
    }
    if (path.endsWith('/existing_invoice/versions') && method === 'GET') {
      versionReads.push(path);
      return route.fulfill({ json: snapshots.length > 1 ? snapshots : [{ ...original, id: 'saved-v6', version: 6 }, original] });
    }
    if (method === 'PUT') {
      updates.push(path);
      if (path.endsWith('/active-v8')) active = { ...active, ...route.request().postDataJSON() };
      return route.fulfill({ json: active });
    }
    if (path.endsWith('/diff')) return route.fulfill({ json: { from_version: 6, to_version: 7, changes: [{ field: 'body', from: 'Old source', to: 'New source' }] } });
    return route.fallback();
  });
  return { original, snapshots, updates, versionReads };
}
