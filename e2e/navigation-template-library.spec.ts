import { test, expect, billingFixture } from './biz-billing/fixtures';
import type { Page } from '@playwright/test';

const source = '<!DOCTYPE html><html><body><p>Hello {{.customer_name}}</p></body></html>';
async function libraryFixture(page: Page) {
  await billingFixture(page);
  let renders = 0, imports = 0;
  let failImport = true, failLibrary = false;
  const templates = Array.from({ length: 30 }, (_, i) => ({ name: `library_${i}`, channel: i === 29 ? 'sms' : 'email', subject: 'Welcome {{.customer_name}}', description: i === 28 ? 'Historical renewal notice' : 'Ready-to-use fixture', body: source, variables: ['customer_name', 'legacy_unused'], metadata: { category: 'transactional', sample_data: { customer_name: 'Aarav' } } }));
  await page.route('**/v1/templates/**', async route => {
    const path = new URL(route.request().url()).pathname.replace(/\/$/, '');
    if (path === '/v1/templates/library') return route.fulfill(failLibrary ? { status: 503, json: { message: 'Library unavailable' } } : { json: { templates } });
    if (path.endsWith('/render')) { renders++; return route.fulfill({ json: { rendered_body: source.replace('{{.customer_name}}', 'Aarav') } }); }
    if (path.endsWith('/clone')) {
      imports++;
      expect(route.request().postDataJSON()).toEqual({});
      if (failImport) return route.fulfill({ status: 503, json: { message: 'Please retry import' } });
      return route.fulfill({ json: { ...templates[28], id: 'imported-renewal', app_id: 'billing-a' } });
    }
    if (path === '/v1/templates') return route.fulfill({ json: { templates: imports ? [{ ...templates[28], id: 'imported-renewal', app_id: 'billing-a', status: 'active', version: 1 }] : [], total: imports ? 1 : 0, limit: 20, offset: 0 } });
    return route.fallback();
  });
  return { get renders() { return renders; }, get imports() { return imports; }, templates,
    allowImport() { failImport = false; }, breakLibrary() { failLibrary = true; }, restoreLibrary() { failLibrary = false; } };
}

for (const width of [390, 768, 1280]) {
  test(`library is compact, searchable and previews on demand at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const fixture = await libraryFixture(page);
    await page.goto('/apps/billing-a?tab=browse-library');
    await expect(page.getByRole('article')).toHaveCount(30);
    const layout = await page.getByRole('tablist', { name: 'Library channels' }).evaluate(element => ({
      bottom: element.getBoundingClientRect().bottom,
      childBottom: Math.max(...Array.from(element.children, child => child.getBoundingClientRect().bottom)),
      nextTop: element.parentElement!.nextElementSibling!.getBoundingClientRect().top,
    }));
    expect(layout.childBottom).toBeLessThanOrEqual(layout.bottom + 1);
    expect(layout.nextTop).toBeGreaterThanOrEqual(layout.childBottom);
    const lastImport = page.getByRole('article', { name: 'library_29', exact: true }).getByRole('button', { name: 'Import', exact: true });
    await lastImport.scrollIntoViewIfNeeded();
    const bottomNavigation = page.getByRole('navigation', { name: 'Application navigation' });
    if (await bottomNavigation.isVisible()) {
      expect((await lastImport.boundingBox())!.y + (await lastImport.boundingBox())!.height).toBeLessThanOrEqual((await bottomNavigation.boundingBox())!.y);
    }
    expect(fixture.renders).toBe(0);
    await expect(page.locator('iframe')).toHaveCount(0);
    await page.getByRole('searchbox', { name: 'Search library', exact: true }).fill('HISTORICAL');
    const row = page.getByRole('article', { name: 'library_28', exact: true });
    await expect(page.getByRole('article')).toHaveCount(1);
    await row.getByRole('button', { name: 'Preview', exact: true }).click();
    const iframe = page.locator('iframe[title="Fullscreen Preview: library_28"]');
    await expect(iframe).toBeVisible();
    await expect(page.getByText('Subject: Welcome Aarav', { exact: true })).toBeVisible();
    await expect(iframe).toHaveAttribute('srcdoc', source.replace('{{.customer_name}}', 'Aarav'));
    await expect(iframe).toHaveAttribute('sandbox', '');
    for (const [name, width] of [['Desktop', 1024], ['Tablet', 768], ['Mobile', 390]] as const) {
      const control = page.getByRole('group', { name: 'Email preview size' }).getByRole('button', { name, exact: true });
      await control.click();
      await expect(control).toHaveText('');
      await expect(iframe).toHaveAttribute('width', String(width));
      await expect(iframe).toHaveAttribute('sandbox', '');
    }
    expect(fixture.renders).toBe(1);
    await page.keyboard.press('Escape');
    await row.getByRole('button', { name: 'Preview', exact: true }).click();
    await expect(iframe).toBeVisible();
    expect(fixture.renders).toBe(1);
    await page.keyboard.press('Escape');
    await page.getByRole('searchbox', { name: 'Search library', exact: true }).fill('');
    await page.getByRole('tab', { name: /SMS/ }).click();
    await expect(page.getByRole('article')).toHaveCount(1);
    await expect(page.getByRole('article', { name: 'library_29', exact: true })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(true);
    expect(fixture.imports).toBe(0);
    expect(fixture.templates[28].body).toBe(source);
  });
}

test('library imports recover from failure and repeated clicks submit one copy', async ({ page }) => {
  const fixture = await libraryFixture(page);
  await page.goto('/apps/billing-a?tab=browse-library');
  await page.getByRole('searchbox', { name: 'Search library', exact: true }).fill('Historical');
  const button = page.getByRole('article', { name: 'library_28', exact: true }).getByRole('button', { name: 'Import', exact: true });
  await button.evaluate(element => { (element as HTMLButtonElement).click(); (element as HTMLButtonElement).click(); });
  await expect(page.getByText('Please retry import', { exact: true })).toBeVisible();
  expect(fixture.imports).toBe(1);
  fixture.allowImport();
  await button.click();
  await expect(page).toHaveURL(/tab=templates/);
  await expect(page.getByRole('article', { name: 'library_28', exact: true })).toBeVisible();
  expect(fixture.imports).toBe(2);
});

test('library load failure remains recoverable without losing the search', async ({ page }) => {
  const fixture = await libraryFixture(page);
  fixture.breakLibrary();
  await page.goto('/apps/billing-a?tab=browse-library');
  await expect(page.getByRole('alert')).toContainText('Could not load');
  await page.getByRole('searchbox', { name: 'Search library', exact: true }).fill('Historical');
  fixture.restoreLibrary();
  await page.getByRole('button', { name: 'Retry', exact: true }).click();
  await expect(page.getByRole('article', { name: 'library_28', exact: true })).toBeVisible();
  await expect(page.getByRole('article')).toHaveCount(1);
});
