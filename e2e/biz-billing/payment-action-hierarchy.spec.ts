import { test, expect } from './fixtures';
import { financialFixture } from './financial-fixture';

for (const theme of ['light', 'dark'] as const) {
  for (const width of [360, 768, 1440]) {
    test(`payment status and refund actions have distinct roles in ${theme} at ${width}px`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.addInitScript(value => localStorage.setItem('frn-theme', value), theme);
      const fixture = await financialFixture(page);
      await page.goto('/apps/billing-a?tab=biz-billing&billing_view=payments');
      const openRefund = page.getByRole('button', { name: 'Refund payment', exact: true });
      const success = page.getByText('success', { exact: true });
      await expect(openRefund).toHaveAttribute('data-variant', 'outline');
      await expect(success).toHaveAttribute('data-variant', 'outline');
      const statusBackground = await success.evaluate(element => getComputedStyle(element).backgroundColor);
      expect(statusBackground).not.toBe(await openRefund.evaluate(element => getComputedStyle(element).backgroundColor));
      if (width === 1440) {
        const selectedSection = page.getByRole('navigation', { name: 'Business billing sections', exact: true })
          .getByRole('button', { name: 'Payments', exact: true });
        await expect(selectedSection).toHaveAttribute('aria-current', 'page');
        expect(statusBackground).not.toBe(await selectedSection.evaluate(element => getComputedStyle(element).backgroundColor));
      }
      await openRefund.click();
      const dialog = page.getByRole('dialog', { name: 'Refund payment', exact: true });
      const confirm = dialog.getByRole('button', { name: 'Confirm refund', exact: true });
      await expect(confirm).toHaveAttribute('data-variant', 'destructive');
      await expect(confirm).toBeDisabled();
      await expect(dialog.getByLabel('I confirm this refund', { exact: true })).not.toBeChecked();
      await dialog.getByRole('button', { name: 'Close', exact: true }).click();
      await expect(dialog).toBeHidden();
      expect(fixture.requests).toHaveLength(0);
      expect(fixture.payments[0].refunded_paisa).toBe(0);
    });
  }
}
