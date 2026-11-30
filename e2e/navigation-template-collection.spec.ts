import { test, expect, billingFixture } from './biz-billing/fixtures';
import type { Page } from '@playwright/test';

async function collectionFixture(page: Page) {
  const fixture = await billingFixture(page);
  const templates = Array.from({ length: 85 }, (_, index) => ({
    id: `existing-template-${index}`, app_id: 'billing-a',
    name: index === 84 ? 'historical_invoice_084' : `customer_update_${String(index).padStart(3, '0')}`,
    channel: ['email', 'sms', 'webhook'][index % 3], version: 3, status: 'active',
    description: index === 0 ? 'A long-standing customer template with a detailed description that should remain readable without expanding every record.' : 'Existing customer template',
    subject: 'Hello {{.customer_name}}', body: '<p>Hello {{.customer_name}}, invoice {{invoice_number}}</p>',
    variables: ['customer_name', 'invoice_number'], created_at: '2025-01-01T00:00:00Z',
  }));
  const reads: URL[] = [];
  let failNext = false;
  await page.route('**/v1/templates/**', async route => {
    const url = new URL(route.request().url());
    const path = url.pathname.replace(/\/$/, '');
    if (route.request().method() !== 'GET') return route.fallback();
    if (path.endsWith('/versions')) return route.fulfill({ json: [1, 2, 3].map(version => ({ ...templates[0], version })) });
    if (path !== '/v1/templates') return route.fallback();
    reads.push(url);
    if (failNext) { failNext = false; return route.fulfill({ status: 503, json: { error: 'Temporary test failure' } }); }
    const search = (url.searchParams.get('search') || '').toLowerCase();
    const channel = url.searchParams.get('channel');
    const filtered = templates.filter(template => template.name.toLowerCase().includes(search) && (!channel || template.channel === channel));
    const offset = Number(url.searchParams.get('offset') || 0), limit = Number(url.searchParams.get('limit') || 20);
    return route.fulfill({ json: { templates: filtered.slice(offset, offset + limit), total: filtered.length, limit, offset } });
  });
  return { ...fixture, reads, failNext: () => { failNext = true; } };
}

for (const theme of ['light', 'dark']) for (const width of [390, 768, 1280]) {
  test(`compact existing template collection at ${width}px in ${theme} theme`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.addInitScript(value => localStorage.setItem('frn-theme', value), theme);
    const fixture = await collectionFixture(page);
    await page.goto('/apps/billing-a?tab=templates');
    await expect(page.getByText('85 Total', { exact: true })).toBeVisible();
    if (theme === 'dark') await expect(page.locator('html')).toHaveClass(/\bdark\b/);
    else await expect(page.locator('html')).not.toHaveClass(/\bdark\b/);
    await expect(page.getByRole('article')).toHaveCount(20);
    const first = page.getByRole('article', { name: 'customer_update_000', exact: true });
    await expect(first.getByRole('button', { name: 'Edit', exact: true })).toBeVisible();
    await expect(first.getByRole('button', { name: 'Preview', exact: true })).toBeVisible();
    await expect(first.getByRole('button', { name: 'Details', exact: true })).toHaveAttribute('aria-expanded', 'false');
    expect((await first.boundingBox())!.height).toBeLessThan(width < 640 ? 230 : 170);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await first.getByRole('button', { name: 'Details', exact: true }).click();
    await expect(first.getByRole('button', { name: 'Preview', exact: true })).toHaveCount(1);
    await expect(first.getByRole('button', { name: 'Edit', exact: true })).toHaveCount(1);
    await expect(first).toContainText('Hello {{.customer_name}}, invoice {{invoice_number}}');
    for (const name of ['Compare', 'Test', 'Controls', 'Save Version', 'Delete', 'Copy ID']) await expect(first.getByRole('button', { name, exact: true })).toBeVisible();
    await first.getByRole('button', { name: 'Hide details', exact: true }).click();
    await first.getByRole('button', { name: 'Edit', exact: true }).click();
    await expect(page.getByLabel('Template Name', { exact: true })).toHaveValue('customer_update_000');
    await expect(page.getByLabel('Template Name', { exact: true })).toBeDisabled();
    await page.getByRole('button', { name: 'Cancel', exact: true }).click();
    expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
  });
}

test('search reaches old templates beyond the visible page and combines with channel', async ({ page }) => {
  const fixture = await collectionFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  await expect(page.getByText('85 Total', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Next', exact: true }).click();
  await expect(page.getByText('85 total · Page 2 of 5', { exact: true })).toBeVisible();
  await page.getByRole('searchbox', { name: 'Search templates', exact: true }).fill('HISTORICAL_INVOICE');
  await expect(page.getByRole('article', { name: 'historical_invoice_084', exact: true })).toBeVisible();
  await expect(page.getByText('1 Result', { exact: true })).toBeVisible();
  await page.getByRole('combobox', { name: 'Filter by channel', exact: true }).click();
  await page.getByRole('option', { name: 'SMS', exact: true }).click();
  await expect(page.getByText('No templates match these filters.', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Clear filters', exact: true }).click();
  await expect(page.getByText('85 Total', { exact: true })).toBeVisible();
  expect(fixture.reads.some(url => url.searchParams.get('search') === 'HISTORICAL_INVOICE' && url.searchParams.get('offset') === '0')).toBe(true);
  expect(fixture.reads.every(url => Number(url.searchParams.get('limit')) <= 20)).toBe(true);
});

test('failed collection reads retain filters and offer recovery without writes', async ({ page }) => {
  const fixture = await collectionFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  await expect(page.getByText('85 Total', { exact: true })).toBeVisible();
  fixture.failNext();
  await page.getByRole('searchbox', { name: 'Search templates', exact: true }).fill('historical');
  await expect(page.getByRole('alert')).toContainText('Could not load templates');
  await expect(page.getByRole('searchbox', { name: 'Search templates', exact: true })).toHaveValue('historical');
  await page.getByRole('button', { name: 'Retry templates', exact: true }).click();
  await expect(page.getByRole('article', { name: 'historical_invoice_084', exact: true })).toBeVisible();
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});
