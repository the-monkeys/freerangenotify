import { test, expect, billingFixture } from './biz-billing/fixtures';

test('slow integration module does not hide application fields or navigation', async ({ page }) => {
  await billingFixture(page);
  let release!: () => void;
  const integrationModule = new Promise<void>(resolve => { release = resolve; });
  let requested = false;
  await page.route(/\/(?:assets\/AppCodeSamples-[^/]+\.js|src\/components\/apps\/AppCodeSamples\.tsx)(?:\?.*)?$/, async route => {
    requested = true;
    await integrationModule;
    await route.continue();
  });
  try {
    await page.goto('/apps/billing-a');
    await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Billing Business');
    await expect(page.getByRole('button', { name: 'Save', exact: true })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Templates', exact: true })).toBeVisible();
    await expect(page.getByRole('status')).toHaveText('Loading integration samples...');
    expect(requested).toBe(true);
  } finally {
    release();
  }
  await expect(page.getByText('Integration Boilerplate', { exact: true })).toBeVisible();
});
