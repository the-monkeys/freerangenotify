import { test, expect } from './fixtures';
import { financialFixture } from './financial-fixture';

for (const width of [360, 768, 1280]) {
  test(`recovered refund closes its completed form at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const fixture = await financialFixture(page, { lostRefundReply: true });
    await page.goto('/apps/billing-a?tab=biz-billing&billing_view=payments');
    await page.getByRole('button', { name: 'Refund payment', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Refund payment', exact: true });
    await dialog.getByLabel('Refund amount (USD)', { exact: true }).fill('1.00');
    await dialog.getByLabel('Refund reason', { exact: true }).fill('Cash returned');
    await dialog.getByLabel('I confirm this refund', { exact: true }).check();
    await dialog.getByRole('button', { name: 'Confirm refund', exact: true }).click();
    await expect(dialog.getByRole('status')).toContainText('Refund pending');
    await expect(dialog.getByLabel('Refund amount (USD)', { exact: true })).toBeDisabled();
    expect(fixture.payments[0].refunded_paisa).toBe(100);
    await dialog.getByRole('button', { name: 'Retry saved request', exact: true }).click();
    await expect(dialog).toBeHidden();
    const writes = fixture.requests.filter(request => request.path === '/biz/payments/original-payment/refund');
    expect(writes).toHaveLength(2);
    expect(new Set(writes.map(request => request.key)).size).toBe(1);
    expect(fixture.payments[0].refunded_paisa).toBe(100);
    expect(fixture.invoices.find(invoice => invoice.id === 'paid')?.amount_paid_paisa).toBe(1180);
    await page.getByRole('button', { name: 'Refund payment', exact: true }).click();
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText('Refund completed.', { exact: true })).toHaveCount(0);
    await expect(dialog.getByLabel('Refund amount (USD)', { exact: true })).toHaveValue('10.8');
    await expect(dialog.getByLabel('Refund reason', { exact: true })).toHaveValue('');
    await expect(dialog.getByLabel('I confirm this refund', { exact: true })).not.toBeChecked();
    await expect(dialog.getByRole('button', { name: 'Confirm refund', exact: true })).toBeDisabled();
  });
}

test('provider-pending refund keeps its form locked while checking the saved action', async ({ page }) => {
  const fixture = await financialFixture(page);
  await page.route('**/v1/biz/payments/original-payment/refund', route => route.fulfill({
    status: 503,
    json: { code: 'BILLING_GATEWAY_PENDING', operation_id: 'pending-refund', retryable: true },
  }));
  await page.route('**/v1/biz/gateway-effects/pending-refund', route => route.fulfill({
    json: { success: true, data: { state: 'pending' } },
  }));
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=payments');
  await page.getByRole('button', { name: 'Refund payment', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Refund payment', exact: true });
  await dialog.getByLabel('Refund amount (USD)', { exact: true }).fill('1.00');
  await dialog.getByLabel('Refund reason', { exact: true }).fill('Provider confirmation pending');
  await dialog.getByLabel('I confirm this refund', { exact: true }).check();
  await dialog.getByRole('button', { name: 'Confirm refund', exact: true }).click();
  await dialog.getByRole('button', { name: 'Check saved action', exact: true }).click();
  await expect(dialog.getByRole('status')).toContainText('Payment provider confirmation is still required');
  await expect(dialog).toBeVisible();
  await expect(dialog.getByLabel('Refund reason', { exact: true })).toHaveValue('Provider confirmation pending');
  await expect(dialog.getByRole('button', { name: 'Confirm refund', exact: true })).toBeDisabled();
  expect(fixture.payments[0].refunded_paisa).toBe(0);
});
