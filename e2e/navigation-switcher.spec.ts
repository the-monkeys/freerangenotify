import type { Page } from '@playwright/test';
import { test, expect, billingFixture } from './biz-billing/fixtures';

async function switching(page: Page, options: { fail?: boolean; delayed?: Promise<void> } = {}) {
  const billing = await billingFixture(page);
  const apps = [
    { app_id: 'billing-a', app_name: 'Aarav Textiles', api_key: 'dashboard:billing-a', admin_user_id: 'owner', settings: {} },
    { app_id: 'billing-b', app_name: 'Aarav Textiles', api_key: 'dashboard:billing-b', admin_user_id: 'owner', settings: {} },
    { app_id: 'clinic-c', app_name: 'Clinic Care', api_key: 'dashboard:clinic-c', admin_user_id: 'owner', settings: {} },
  ];
  const reads: number[] = [];
  await page.route(/\/v1\/apps\/?(?:\?.*)?$/, async route => {
    if (options.fail) return route.fulfill({ status: 503, json: { error: 'Fixture list unavailable' } });
    await options.delayed;
    const number = Number(new URL(route.request().url()).searchParams.get('page') || 1);
    reads.push(number);
    return route.fulfill({ json: { success: true, data: { applications: apps.slice((number - 1) * 2, number * 2), total_count: apps.length, page: number, page_size: 2 } } });
  });
  return { apps, reads, writes: billing.writes };
}

test('application switcher distinguishes duplicate names and resets app context', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const fixture = await switching(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=invoices&environment=old-scope&invoice_id=old');
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  const sheet = page.getByRole('dialog', { name: 'Switch application' });
  await expect(sheet).toBeVisible();
  await expect(sheet.getByRole('button', { name: /Aarav Textiles.*billing-a/ })).toBeVisible();
  await sheet.getByRole('button', { name: /Aarav Textiles.*billing-b/ }).click();
  await expect(page).toHaveURL('http://127.0.0.1:3011/apps/billing-b?tab=overview');
  await expect(sheet).toBeHidden();
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  await sheet.getByPlaceholder('Search applications').fill('clinic');
  await expect(sheet.getByRole('button', { name: /Clinic Care/ })).toBeVisible();
  await expect(sheet.getByRole('button', { name: /Aarav Textiles/ })).toHaveCount(0);
  expect(fixture.reads).toContain(2);
  await sheet.getByPlaceholder('Search applications').fill('not found');
  await expect(sheet.getByText('No applications match your search.')).toBeVisible();
  await page.goBack();
  await expect(sheet).toBeHidden();
});

test('application list failures are visible and do not permit stale selection', async ({ page }) => {
  const options = { fail: false };
  await switching(page, options);
  await page.goto('/apps/billing-a');
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  const sheet = page.getByRole('dialog', { name: 'Switch application' });
  await expect(sheet.getByRole('button', { name: /Aarav Textiles.*billing-a/ })).toBeVisible();
  await sheet.getByRole('button', { name: 'Close', exact: true }).click();
  options.fail = true;
  await page.route('**/v1/admin/me', route => route.fulfill({ json: { user_id: 'another-owner', full_name: 'Another owner', email: 'other@example.invalid', phone_verified: true } }));
  await page.reload();
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  await expect(sheet.getByRole('alert')).toContainText('Could not load applications');
  await expect(sheet.getByRole('button', { name: 'Retry applications', exact: true })).toBeVisible();
  await expect(sheet.getByRole('button', { name: /Aarav Textiles/ })).toHaveCount(0);
  options.fail = false;
  await sheet.getByRole('button', { name: 'Retry applications', exact: true }).click();
  await expect(sheet.getByRole('button', { name: /Clinic Care/ })).toBeVisible();
});

test('app switching preserves dirty settings when cancelled and current-app selection does not discard them', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const fixture = await switching(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=settings');
  await page.getByLabel('Business name', { exact: true }).fill('Unsaved business');
  let confirmations = 0;
  page.on('dialog', async dialog => { confirmations++; await dialog.dismiss(); });
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  const sheet = page.getByRole('dialog', { name: 'Switch application' });
  await sheet.getByRole('button', { name: /Aarav Textiles.*billing-a/ }).click();
  await expect(sheet).toBeHidden();
  expect(confirmations).toBe(0);
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Unsaved business');
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  await sheet.getByRole('button', { name: /Aarav Textiles.*billing-b/ }).click();
  expect(confirmations).toBe(1);
  await expect(sheet).toBeVisible();
  await sheet.getByRole('button', { name: 'Close', exact: true }).click();
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Unsaved business');
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

test('switcher loading is explicit and delayed old application details cannot replace the new app', async ({ page }) => {
  let release!: () => void;
  const delayed = new Promise<void>(resolve => { release = resolve; });
  await switching(page, { delayed });
  let releaseDetails!: () => void;
  const details = new Promise<void>(resolve => { releaseDetails = resolve; });
  await page.route('**/v1/apps/billing-a', async route => {
    await details;
    await route.fulfill({ json: { success: true, data: { app_id: 'billing-a', app_name: 'Old app response', api_key: 'dashboard:billing-a', admin_user_id: 'owner', settings: {} } } });
  });
  await page.goto('/apps/billing-a');
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  const sheet = page.getByRole('dialog', { name: 'Switch application' });
  await expect(sheet.getByRole('status')).toContainText('Loading applications');
  release();
  await sheet.getByRole('button', { name: /Aarav Textiles.*billing-b/ }).click();
  await expect(page.getByRole('button', { name: 'Switch application', exact: true })).toContainText('Second Business');
  releaseDetails();
  await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Second Business');
  await expect(page.getByRole('button', { name: 'Switch application', exact: true })).not.toContainText('Old app response');
});

test('short-screen application switcher keeps choices and help reachable', async ({ page }) => {
  await page.setViewportSize({ width: 768, height: 320 });
  await switching(page);
  await page.goto('/apps/billing-a?tab=biz-billing');
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  const sheet = page.getByRole('dialog', { name: 'Switch application', exact: true });
  const current = sheet.getByRole('button', { name: /Aarav Textiles.*billing-a/ });
  await expect(current).toBeInViewport({ ratio: 0.9 });
  await current.click();
  await expect(sheet).toBeHidden();
  await expect(page).toHaveURL(/\/apps\/billing-a\?/);
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  await sheet.getByRole('link', { name: 'Help & documentation', exact: true }).click();
  await expect(page).toHaveURL(/\/docs\/getting-started/);
});
