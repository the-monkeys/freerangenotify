import type { Page } from '@playwright/test';
import { test, expect, billingFixture } from './biz-billing/fixtures';

async function accountFixture(page: Page) {
  const fixture = await billingFixture(page);
  const scopes: string[] = [];
  const applicationPages: number[] = [];
  await page.route('**/v1/apps/**', async route => {
    const url = new URL(route.request().url());
    if (url.pathname.replace(/\/$/, '') !== '/v1/apps' || route.request().method() !== 'GET') return route.fallback();
    const pageNumber = Number(url.searchParams.get('page') || 1);
    applicationPages.push(pageNumber);
    const id = pageNumber === 1 ? 'billing-a' : 'billing-b';
    return route.fulfill({ json: { success: true, data: { applications: [{ app_id: id, app_name: id, description: '' }], total_count: 2, page: pageNumber, page_size: 1 } } });
  });
  await page.route('**/v1/billing/**', async route => {
    const url = new URL(route.request().url());
    if (route.request().method() !== 'GET') return route.fallback();
    if (url.pathname.endsWith('/usage/breakdown')) {
      const appID = url.searchParams.get('app_id') || '';
      scopes.push(appID);
      if (appID === 'not-owned') return route.fulfill({ status: 403, json: { error: 'app not found or not owned by this user' } });
      const count = appID === 'billing-a' ? 7 : appID === 'billing-b' ? 11 : 18;
      return route.fulfill({ json: { billing_enabled: true, breakdown: [{ channel: 'email', message_count: count, credits_consumed: count, overage_amount: 0 }] } });
    }
    if (url.pathname.endsWith('/usage')) return route.fulfill({ json: { billing_enabled: true, plan: 'free', credits_remaining: 1500, credits_total: 2000, credits_consumed: 500, usage_percent: 25 } });
    if (url.pathname.endsWith('/subscription')) return route.fulfill({ json: { plan: 'free', status: 'active' } });
    if (url.pathname.endsWith('/plans')) return route.fulfill({ json: { active_version: 'test', plans: [] } });
    if (url.pathname.endsWith('/rates')) return route.fulfill({ json: { active_version: 'test', rates: {} } });
    return route.fallback();
  });
  return { ...fixture, scopes, applicationPages };
}

for (const width of [390, 768, 1280]) {
  test(`one account billing destination is reachable from an application at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const fixture = await accountFixture(page);
    await page.goto('/apps/billing-a');
    await expect(page.getByLabel('Application Name', { exact: true })).toBeVisible();
    if (width < 1024) {
      await expect(page.getByRole('navigation', { name: 'Application navigation' }).getByRole('link', { name: 'Business billing', exact: true })).toBeVisible();
      await page.getByRole('link', { name: 'More', exact: true }).click();
      await expect(page.getByRole('heading', { name: 'More', exact: true })).toBeVisible();
    } else {
      await expect(page.getByRole('link', { name: 'Billing Setup', exact: true })).toBeVisible();
    }
    await expect(page.getByRole('link', { name: 'Notification credits', exact: true })).toHaveCount(0);
    const account = page.getByRole('link', { name: 'Billing & Licensing', exact: true });
    await expect(account).toHaveCount(1);
    await expect(account).toHaveAttribute('href', '/billing');
    await account.click();
    await expect(page).toHaveURL(/\/billing$/);
    await expect(page.getByRole('heading', { name: 'Billing & Licensing', exact: true })).toBeVisible();
    const filter = page.getByLabel('Usage for application', { exact: true });
    const chevron = page.getByTestId('billing-usage-chevron');
    const filterBounds = await filter.boundingBox();
    const arrowBounds = await chevron.boundingBox();
    expect(filterBounds).not.toBeNull();
    expect(arrowBounds).not.toBeNull();
    const inset = filterBounds!.x + filterBounds!.width - arrowBounds!.x - arrowBounds!.width;
    expect(inset).toBeGreaterThanOrEqual(10);
    expect(inset).toBeLessThanOrEqual(16);
    await expect(chevron).toHaveCSS('pointer-events', 'none');
    expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
  });
}

test('legacy application billing bookmarks retain their usage scope at the account page', async ({ page }) => {
  const fixture = await accountFixture(page);
  await page.goto('/apps/billing-a?tab=billing');
  await expect(page).toHaveURL(/\/billing\?app_id=billing-a$/);
  await expect(page.getByRole('heading', { name: 'Billing & Licensing', exact: true })).toBeVisible();
  await expect(page.getByLabel('Usage for application', { exact: true })).toHaveValue('billing-a');
  const email = page.getByRole('row').filter({ has: page.getByRole('cell', { name: 'Email', exact: true }) });
  await expect(email.getByRole('cell').nth(1)).toHaveText('7');
  expect(fixture.scopes).toContain('billing-a');
});

test('application usage filters preserve the account-wide wallet and survive reload', async ({ page }) => {
  const fixture = await accountFixture(page);
  await page.goto('/billing');
  const usage = page.locator('[data-slot="card"]').filter({ hasText: 'Credit Usage' });
  await expect(usage).toContainText('1,500');
  const email = page.getByRole('row').filter({ has: page.getByRole('cell', { name: 'Email', exact: true }) });
  await expect(email.getByRole('cell').nth(1)).toHaveText('18');
  await page.getByLabel('Usage for application', { exact: true }).selectOption('billing-b');
  expect(fixture.applicationPages).toContain(2);
  await expect(email.getByRole('cell').nth(1)).toHaveText('11');
  await expect(usage).toContainText('1,500');
  await page.reload();
  await expect(page.getByLabel('Usage for application', { exact: true })).toHaveValue('billing-b');
  await expect(email.getByRole('cell').nth(1)).toHaveText('11');
  await page.getByLabel('Usage for application', { exact: true }).selectOption('');
  await expect(page).toHaveURL(/\/billing$/);
  await expect(email.getByRole('cell').nth(1)).toHaveText('18');
});

test('denied scoped usage does not masquerade as disabled metering or another app', async ({ page }) => {
  await accountFixture(page);
  await page.goto('/billing?app_id=not-owned');
  await expect(page.getByRole('alert')).toContainText('Could not load usage');
  await expect(page.getByText('Usage metering is not active', { exact: true })).toHaveCount(0);
  await expect(page.getByRole('table')).toHaveCount(0);
  await expect(page.locator('[data-slot="card"]').filter({ hasText: 'Credit Usage' })).toContainText('1,500');
});
