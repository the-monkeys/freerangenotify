import { test, expect, billingFixture } from './biz-billing/fixtures';
import type { Page } from '@playwright/test';

const originalBody = '<!DOCTYPE html>\n<!--[if mso]><table><![endif]-->\n<p style="color:navy">Hello {{.customer_name}}, invoice {{invoice_number}}</p>';
async function editorFixture(page: Page) {
  const fixture = await billingFixture(page);
  let template = { id: 'existing-html', app_id: 'billing-a', name: 'existing_invoice', channel: 'email', version: 7, status: 'active', subject: 'Invoice {{invoice_number}}', body: originalBody, variables: ['customer_name', 'invoice_number', 'legacy_unused'], metadata: { existing: true } };
  const updates: Record<string, unknown>[] = [];
  let failNext = false;
  let release: (() => void) | undefined;
  let hold: Promise<void> | undefined;
  await page.route('**/v1/templates/**', async route => {
    const path = new URL(route.request().url()).pathname.replace(/\/$/, '');
    if (path === '/v1/templates' && route.request().method() === 'GET') return route.fulfill({ json: { templates: [template], total: 1, limit: 20, offset: 0 } });
    if (path === '/v1/templates/existing-html' && route.request().method() === 'PUT') {
      const payload = route.request().postDataJSON();
      updates.push(payload);
      if (hold) await hold;
      if (failNext) { failNext = false; return route.fulfill({ status: 503, json: { error: 'Temporary save failure' } }); }
      template = { ...template, ...payload };
      return route.fulfill({ json: template });
    }
    return route.fallback();
  });
  return { ...fixture, updates, failNext: () => { failNext = true; }, hold: () => { hold = new Promise(resolve => { release = resolve; }); }, release: () => release?.() };
}

test('opening and cancelling an existing HTML template preserves original source and variables', async ({ page }) => {
  const fixture = await editorFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  await page.getByRole('article', { name: 'existing_invoice', exact: true }).getByRole('button', { name: 'Edit', exact: true }).click();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toHaveValue(originalBody);
  await expect(page.getByRole('button', { name: 'Remove variable legacy_unused', exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Cancel', exact: true }).click();
  await page.getByRole('article', { name: 'existing_invoice', exact: true }).getByRole('button', { name: 'Edit', exact: true }).click();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toHaveValue(originalBody);
  expect(fixture.updates).toHaveLength(0);
});

test('failed HTML updates retain source and variables, and retry preserves identity after reload', async ({ page }) => {
  const fixture = await editorFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  await page.getByRole('article', { name: 'existing_invoice', exact: true }).getByRole('button', { name: 'Edit', exact: true }).click();
  const edited = originalBody.replace('Hello', 'Welcome');
  await page.getByRole('textbox', { name: 'Template HTML source', exact: true }).fill(edited);
  fixture.failNext();
  await page.getByRole('button', { name: 'Update Template', exact: true }).click();
  await expect(page.getByText('Temporary save failure', { exact: true })).toBeVisible();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toHaveValue(edited);
  await page.getByRole('button', { name: 'Update Template', exact: true }).click();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toHaveCount(0);
  await page.reload();
  await page.getByRole('article', { name: 'existing_invoice', exact: true }).getByRole('button', { name: 'Edit', exact: true }).click();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toHaveValue(edited);
  expect(fixture.updates).toHaveLength(2);
  expect(fixture.updates[1].variables).toEqual(['customer_name', 'invoice_number', 'legacy_unused']);
  expect(fixture.updates[1]).not.toHaveProperty('id');
  expect(fixture.updates[1]).not.toHaveProperty('name');
  expect(fixture.updates[1]).not.toHaveProperty('channel');
});

test('two synchronous template submits issue one update and lock the source while pending', async ({ page }) => {
  const fixture = await editorFixture(page);
  fixture.hold();
  await page.goto('/apps/billing-a?tab=templates');
  await page.getByRole('article', { name: 'existing_invoice', exact: true }).getByRole('button', { name: 'Edit', exact: true }).click();
  await page.getByRole('textbox', { name: 'Template HTML source', exact: true }).evaluate(element => {
    const form = element.closest('form')!;
    form.requestSubmit(); form.requestSubmit();
  });
  await expect(page.getByRole('button', { name: 'Saving template...', exact: true })).toBeDisabled();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toBeDisabled();
  fixture.release();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toHaveCount(0);
  expect(fixture.updates).toHaveLength(1);
  expect(fixture.updates[0].body).toBe(originalBody);
});
