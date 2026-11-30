import { test, expect, billingFixture } from './biz-billing/fixtures';

for (const width of [390, 768]) test(`compact application navigation keeps everyday pages reachable at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 844 });
  const fixture = await billingFixture(page);
  await page.goto('/apps/billing-a?tab=overview&environment=default&keep=1');
  const navigation = page.getByRole('navigation', { name: 'Application navigation', exact: true });
  await expect(navigation).toBeVisible();
  await expect(navigation.getByRole('link')).toHaveCount(5);
  await navigation.getByRole('link', { name: 'More', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'More', exact: true })).toBeVisible();
  const tools = page.getByRole('navigation', { name: 'All application tools' });
  for (const name of ['Templates', 'Files', 'Workflows', 'Schedules', 'Topics', 'Digest Rules', 'Team', 'Providers', 'Import', 'Environments', 'Settings', 'Integration']) {
    await expect(tools.getByRole('link', { name, exact: true })).toBeVisible();
  }
  await expect(tools.getByRole('button', { name: 'WhatsApp — Upcoming', exact: true })).toBeDisabled();
  await expect(tools.getByRole('link', { name: 'Notification credits', exact: true })).toHaveCount(0);
  await expect(page.getByRole('link', { name: 'Billing & Licensing', exact: true })).toHaveAttribute('href', '/billing');
  await page.getByPlaceholder('Find a tool').fill('template');
  await expect(tools.getByRole('link', { name: 'Templates', exact: true })).toBeVisible();
  await expect(tools.getByRole('link', { name: 'Files', exact: true })).toHaveCount(0);
  await tools.getByRole('link', { name: 'Templates', exact: true }).click();
  await expect(page).toHaveURL(/tab=templates/);
  expect(new URL(page.url()).searchParams.get('environment')).toBe('default');
  expect(new URL(page.url()).searchParams.get('keep')).toBe('1');
  await page.goBack();
  await expect(page.getByRole('heading', { name: 'More', exact: true })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

test('compact navigation respects unsaved billing settings', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const fixture = await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=settings&keep=1');
  await page.getByLabel('Business name', { exact: true }).fill('Unsaved business');
  const home = page.getByRole('navigation', { name: 'Application navigation' }).getByRole('link', { name: 'Home', exact: true });
  page.once('dialog', dialog => dialog.dismiss());
  await home.click();
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Unsaved business');
  page.once('dialog', dialog => dialog.accept());
  await home.click();
  await expect(page).toHaveURL(/tab=overview/);
  expect(new URL(page.url()).searchParams.get('keep')).toBe('1');
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

test('opening More preserves dirty billing settings without a discard prompt', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=settings');
  await page.getByLabel('Business name', { exact: true }).fill('Unsaved business');
  let confirmations = 0;
  page.on('dialog', async dialog => { confirmations++; await dialog.dismiss(); });
  await page.getByRole('navigation', { name: 'Application navigation' }).getByRole('link', { name: 'More', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'More', exact: true })).toBeVisible();
  expect(confirmations).toBe(0);
  await page.getByRole('navigation', { name: 'All application tools' }).getByRole('link', { name: 'Templates', exact: true }).click();
  expect(confirmations).toBe(1);
  await page.goBack();
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Unsaved business');
});

test('compact navigation shortcut opens and closes the tools page', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=overview');
  await expect(page.getByRole('navigation', { name: 'Application navigation' })).toBeVisible();
  await page.keyboard.press('Control+b');
  await expect(page.getByRole('heading', { name: 'More', exact: true })).toBeVisible();
  await page.keyboard.press('Control+b');
  await expect(page.getByRole('heading', { name: 'More', exact: true })).toHaveCount(0);
});

test('tablet catalog pagination remains clickable above the fixed bottom navigation', async ({ page }) => {
  await page.setViewportSize({ width: 768, height: 900 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=catalog');
  await expect(page.getByText('Product 1', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Next products', exact: true }).click();
  await expect(page.getByText('Product 21', { exact: true })).toBeVisible();
});
