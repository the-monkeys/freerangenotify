import { test, expect, billingFixture, chooseBillingSection } from './biz-billing/fixtures';

test('browser Back protects unsaved billing settings before changing sections', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const fixture = await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=catalog');
  await chooseBillingSection(page, 'Business settings');
  await page.getByLabel('Business name', { exact: true }).fill('Keep this draft');
  page.once('dialog', dialog => dialog.dismiss());
  await page.goBack();
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Keep this draft');
  await expect(page).toHaveURL(/billing_view=settings/);
  page.once('dialog', dialog => dialog.accept());
  await page.goBack();
  await expect(page.getByText('Product 1', { exact: true })).toBeVisible();
  await expect(page).toHaveURL(/billing_view=catalog/);
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

test('command-palette navigation also protects dirty billing forms', async ({ page }) => {
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=settings');
  await page.getByLabel('Business name', { exact: true }).fill('Keep this draft');
  await page.keyboard.press('Control+k');
  await page.getByPlaceholder('Search or type a command...').fill('Applications');
  page.once('dialog', dialog => dialog.dismiss());
  await page.getByRole('button', { name: /^Applications/ }).click();
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Keep this draft');
  await expect(page).toHaveURL(/billing_view=settings/);
});
