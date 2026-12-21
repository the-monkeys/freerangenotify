import { test, expect, billingFixture } from './biz-billing/fixtures';

for (const width of [390, 768, 1280]) {
  test(`current application section stays visible and direct at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await billingFixture(page);
    await page.goto('/apps/billing-a');
    const navigation = width < 1024
      ? page.getByRole('navigation', { name: 'Application navigation', exact: true })
      : page.locator('nav').filter({ has: page.getByRole('link', { name: 'Overview', exact: true }) });
    const overview = navigation.getByRole('link', { name: width < 1024 ? 'Home' : 'Overview', exact: true });
    await expect(overview).toHaveAttribute('aria-current', 'page');
    expect(Number(await overview.evaluate(element => getComputedStyle(element).fontWeight))).toBeGreaterThanOrEqual(600);
    await navigation.getByRole('link', { name: 'Subscribers', exact: true }).click();
    const subscribers = navigation.getByRole('link', { name: 'Subscribers', exact: true });
    await expect(subscribers).toHaveAttribute('aria-current', 'page');
    await expect(overview).not.toHaveAttribute('aria-current', 'page');
    expect(Number(await subscribers.evaluate(element => getComputedStyle(element).fontWeight))).toBeGreaterThanOrEqual(600);
    expect(await subscribers.evaluate(element => getComputedStyle(element).backgroundColor))
      .not.toBe(await overview.evaluate(element => getComputedStyle(element).backgroundColor));
    await page.reload();
    await expect(subscribers).toHaveAttribute('aria-current', 'page');
  });
}

test('compact More remains selected when viewing a secondary tool', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  await expect(page.getByRole('navigation', { name: 'Application navigation', exact: true })
    .getByRole('link', { name: 'More', exact: true })).toHaveAttribute('aria-current', 'page');
});
