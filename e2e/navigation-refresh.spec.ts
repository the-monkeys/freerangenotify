import { test, expect, billingFixture } from './biz-billing/fixtures';

test('a delayed environment refresh cannot replace the newly selected application', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  let release!: () => void;
  const late = new Promise<void>(resolve => { release = resolve; });
  let reads = 0;
  await page.route('**/v1/apps/billing-a', async route => {
    reads++;
    if (reads > 1) await late;
    await route.fulfill({ json: { success: true, data: { app_id: 'billing-a', app_name: 'First Business', api_key: 'dashboard:billing-a', admin_user_id: 'owner', settings: {} } } });
  });
  await page.route('**/v1/apps/billing-a/environments', route => route.fulfill({ json: { success: true, data: [{ id: 'staging-a', app_id: 'billing-a', name: 'staging', api_key: 'dashboard:billing-a:staging-a', is_default: false }] } }));
  await page.route(/\/v1\/apps\/?(?:\?.*)?$/, route => route.fulfill({ json: { success: true, data: { applications: [{ app_id: 'billing-a', app_name: 'First Business' }, { app_id: 'billing-b', app_name: 'Second Business' }], total_count: 2, page: 1, page_size: 100 } } }));
  await page.goto('/apps/billing-a?tab=environments');
  await page.getByRole('button', { name: 'Switch to staging', exact: true }).click();
  await expect.poll(() => reads).toBe(2);
  await page.getByRole('button', { name: 'Switch application', exact: true }).click();
  await page.getByRole('button', { name: /Second Business.*billing-b/ }).click();
  await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Second Business');
  const response = page.waitForResponse(result => new URL(result.url()).pathname === '/v1/apps/billing-a');
  release();
  await response;
  await page.waitForLoadState('networkidle');
  await page.getByRole('link', { name: 'Business billing', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Business billing', exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Switch application', exact: true })).toContainText('Second Business');
  await expect(page).toHaveURL(/\/apps\/billing-b\?/);
  expect(await page.evaluate(() => localStorage.getItem('last_app_id'))).toBe('billing-b');
});
