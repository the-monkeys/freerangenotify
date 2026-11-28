import { test, expect, billingFixture } from './biz-billing/fixtures';

const sections = [
  ['setup', 'Setup'], ['overview', 'Overview'], ['catalog', 'Catalog'], ['subscriptions', 'Subscriptions'],
  ['invoices', 'Invoices'], ['payments', 'Payments'], ['deliveries', 'Messages / receipts'],
  ['settings', 'Business settings'], ['advanced', 'Advanced'],
] as const;

for (const width of [390, 768]) test(`billing section picker keeps every section reachable at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 640 });
  const fixture = await billingFixture(page, { role: 'viewer' });
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=setup&environment=default&keep=1');
  const picker = page.getByRole('button', { name: 'Choose billing section', exact: true });
  for (const [value, label] of sections) {
    await picker.click();
    const sheet = page.getByRole('dialog', { name: 'Billing sections' });
    await expect(sheet.getByRole('button').filter({ hasText: /^(Setup|Overview|Catalog|Subscriptions|Invoices|Payments|Messages \/ receipts|Business settings|Advanced)$/ })).toHaveCount(9);
    await sheet.getByRole('button', { name: label, exact: true }).click();
    await expect(sheet).toBeHidden();
    await expect(picker).toContainText(label);
    expect(new URL(page.url()).searchParams.get('billing_view')).toBe(value);
    expect(new URL(page.url()).searchParams.get('environment')).toBe('default');
    expect(new URL(page.url()).searchParams.get('keep')).toBe('1');
    await expect(page.getByText('Read-only billing access', { exact: true })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  }
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

test('billing picker history closes first and section selections remain navigable', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=catalog');
  const picker = page.getByRole('button', { name: 'Choose billing section', exact: true });
  const sheet = page.getByRole('dialog', { name: 'Billing sections' });
  await picker.click();
  await page.goBack();
  await expect(sheet).toBeHidden();
  await page.goForward();
  await expect(sheet).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(sheet).toBeHidden();
  await expect(picker).toBeFocused();
  await picker.click();
  await sheet.getByRole('button', { name: 'Invoices', exact: true }).click();
  await expect(picker).toContainText('Invoices');
  await page.goBack();
  await expect(picker).toContainText('Catalog');
  await expect(sheet).toBeHidden();
});

test('billing section selection protects unsaved settings and does not create duplicate page entries', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 640 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=settings');
  await page.getByLabel('Business name', { exact: true }).fill('Unsaved clinic');
  const picker = page.getByRole('button', { name: 'Choose billing section', exact: true });
  await picker.click();
  const sheet = page.getByRole('dialog', { name: 'Billing sections' });
  page.once('dialog', dialog => dialog.dismiss());
  await sheet.getByRole('button', { name: 'Invoices', exact: true }).click();
  await expect(sheet).toBeVisible();
  await sheet.getByRole('button', { name: 'Business settings', exact: true }).click();
  await expect(sheet).toBeHidden();
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Unsaved clinic');
  const history = await page.evaluate(() => window.history.length);
  await picker.click();
  await sheet.getByRole('button', { name: 'Business settings', exact: true }).click();
  expect(await page.evaluate(() => window.history.length)).toBeLessThanOrEqual(history + 1);
});

test('wide billing navigation uses one section row and adapts to content width', async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1000 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing');
  const nav = page.getByRole('navigation', { name: 'Business billing sections' });
  await expect(nav.getByRole('button', { name: 'Invoices', exact: true })).toBeVisible();
  const boxes = await nav.getByRole('button').evaluateAll(elements => elements.map(el => el.getBoundingClientRect().top));
  expect(new Set(boxes).size).toBe(1);
  await page.setViewportSize({ width: 1100, height: 900 });
  await expect(page.getByRole('button', { name: 'Choose billing section', exact: true })).toBeVisible();
});
