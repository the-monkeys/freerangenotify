import { test, expect, billingFixture } from './biz-billing/fixtures';
import type { Page } from '@playwright/test';

async function emailFixture(page: Page) {
  await billingFixture(page);
  let renders = 0;
  const writes: string[] = [];
  const html = '<!DOCTYPE html><html><head><style>.columns{display:grid;grid-template-columns:1fr 1fr}@media(max-width:600px){.columns{grid-template-columns:1fr}}</style></head><body><div class="columns"><p>Email preview</p><p><span data-frn-var="customer_name" contenteditable="true">Customer</span></p></div></body></html>';
  await page.route('**/v1/templates/**', async route => {
    const path = new URL(route.request().url()).pathname.replace(/\/$/, '');
    if (path === '/v1/templates' && route.request().method() === 'GET') return route.fulfill({ json: { templates: ['email', 'sms'].map(channel => ({ id: `preview-${channel}`, app_id: 'billing-a', name: `${channel}_invoice`, channel, version: 1, status: 'active', body: '<p>Hello {{.customer_name}}</p>', variables: ['customer_name'], metadata: { sample_data: { customer_name: 'Customer' } } })), total: 2, limit: 20, offset: 0 } });
    if (path.endsWith('/render') && route.request().method() === 'POST') { renders++; return route.fulfill({ json: { rendered_body: html, attribute_variables: [] } }); }
    if (route.request().method() !== 'GET') writes.push(path);
    return route.fallback();
  });
  return { get renders() { return renders; }, writes };
}

for (const width of [390, 768, 1280]) {
  test(`email device previews preserve content and variables at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const fixture = await emailFixture(page);
    await page.goto('/apps/billing-a?tab=templates');
    await page.getByRole('article', { name: 'email_invoice', exact: true }).getByRole('button', { name: 'Preview', exact: true }).click();
    const iframe = page.locator('iframe[title="Editable Rendered Preview"]');
    await expect(iframe).toBeVisible();
    const source = await iframe.getAttribute('srcdoc');
    await page.getByRole('button', { name: 'Show Variables', exact: true }).click();
    await page.getByLabel(/customer name/i).fill('Aarav Sharma');
    const frame = page.frameLocator('iframe[title="Editable Rendered Preview"]');
    await frame.locator('[data-frn-var="customer_name"]').fill('Aarav Sharma');
    const renderCount = fixture.renders;
    const headingBounds = await page.getByText('Notification Templates', { exact: true }).boundingBox();
    for (const [label, target] of [['Desktop', 1024], ['Tablet', 768], ['Mobile', 390]] as const) {
      const button = page.getByRole('group', { name: 'Email preview size', exact: true }).getByRole('button', { name: label, exact: true });
      await button.click();
      await expect(button).toHaveText('');
      await expect(button).toHaveAttribute('aria-pressed', 'true');
      await expect(iframe).toHaveAttribute('width', String(target));
      await expect(iframe).toHaveAttribute('srcdoc', source!);
      await expect(iframe).toHaveAttribute('sandbox', 'allow-scripts');
      const columns = await page.frameLocator('iframe[title="Editable Rendered Preview"]').locator('.columns').evaluate(element => getComputedStyle(element).gridTemplateColumns.split(' ').length);
      expect(columns).toBe(target < 600 ? 1 : 2);
      await expect(page.getByLabel(/customer name/i)).toHaveValue('Aarav Sharma');
      await expect(frame.locator('[data-frn-var="customer_name"]')).toHaveText('Aarav Sharma');
      expect(fixture.renders).toBe(renderCount);
      const bounds = await page.getByTestId('email-preview-surface').boundingBox();
      expect(bounds!.width).toBeLessThanOrEqual(width);
      const containment = await page.getByTestId('email-preview-surface').evaluate(element => ({ frameRight: element.getBoundingClientRect().right, containerRight: element.parentElement!.getBoundingClientRect().right }));
      expect(containment.frameRight).toBeLessThanOrEqual(containment.containerRight + 1);
      expect(await page.getByText('Notification Templates', { exact: true }).boundingBox()).toEqual(headingBounds);
    }
    expect(fixture.writes).toHaveLength(0);
  });
}

test('email size controls do not replace non-email previews', async ({ page }) => {
  await emailFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  await page.getByRole('article', { name: 'sms_invoice', exact: true }).getByRole('button', { name: 'Preview', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Rendered: sms_invoice', exact: true })).toBeVisible();
  await expect(page.getByRole('group', { name: 'Email preview size', exact: true })).toHaveCount(0);
});
