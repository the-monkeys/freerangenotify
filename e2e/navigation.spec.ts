import { test, expect, billingFixture } from './biz-billing/fixtures';

test('workspace drawer has clear touch controls and closes repeatedly', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  await page.goto('/apps');
  const opener = page.getByRole('button', { name: 'Open navigation', exact: true });
  await expect(opener).toBeVisible();
  const target = await opener.boundingBox();
  expect(target?.width).toBeGreaterThanOrEqual(44);
  expect(target?.height).toBeGreaterThanOrEqual(44);
  for (let repeat = 0; repeat < 2; repeat++) {
    await opener.click();
    const drawer = page.getByRole('dialog');
    await expect(drawer).toBeVisible();
    await drawer.getByRole('button', { name: 'Close navigation', exact: true }).click();
    await expect(drawer).toBeHidden();
    await expect(opener).toBeFocused();
  }
});
