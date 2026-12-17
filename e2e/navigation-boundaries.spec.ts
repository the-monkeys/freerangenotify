import { test, expect, billingFixture } from './biz-billing/fixtures';

for (const theme of ['light', 'dark']) {
  test(`overview cards use the shared boundary color in ${theme} mode`, async ({ page }) => {
    await page.addInitScript(mode => localStorage.setItem('frn-theme', mode), theme);
    await billingFixture(page);
    await page.goto('/apps/billing-a');
    await expect(page.getByLabel('Application Name', { exact: true })).toBeVisible();
    expect(await page.locator('html').evaluate(element => element.classList.contains('dark'))).toBe(theme === 'dark');
    const boundary = await page.getByLabel('Application Name', { exact: true }).evaluate(element => {
      const card = element.closest('[data-slot="card"]');
      if (!card) throw new Error('Application details card is missing');
      return {
        ring: getComputedStyle(card).getPropertyValue('--tw-ring-color').trim(),
        expected: getComputedStyle(document.documentElement).getPropertyValue('--border').trim(),
      };
    });
    expect(boundary.ring).toBe(boundary.expected);
  });
}
