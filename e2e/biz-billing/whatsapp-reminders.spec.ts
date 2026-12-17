import { test, expect, chooseBillingSection, billingFixture } from './fixtures';
import { financialFixture } from './financial-fixture';

// Historical WhatsApp receipts remain readable. New payment reminders use
// supported channels and must never discover or submit legacy provider content.
for (const channel of ['email', 'sms']) {
  test(`${channel} billing broadcast keeps the payment link and sends only after confirmation`, async ({ page }) => {
    await billingFixture(page);
    const sent: any[] = [];
    const discovery: string[] = [];
    await page.route('**/v1/apps/billing-a', route => route.fulfill({json: {data: {
      app_id: 'billing-a', app_name: 'Billing Business', api_key: 'dashboard:billing-a',
      role: 'owner', admin_user_id: 'owner', owner_phone_verified: true, settings: {},
    }}}));
    await page.route('**/v1/templates/**', r => r.fulfill({ json: { templates: [{
      id: 'billing-reminder', app_id: 'billing-a', channel, name: 'Invoice reminder',
      status: 'active', body: 'Pay invoice at {{.payment_link}}', variables: ['payment_link'],
    }], total: 1 } }));
    await page.route(/\/v1\/(twilio|whatsapp)\/templates/, route => {
      discovery.push(route.request().url());
      return route.abort();
    });
    await page.route('**/v1/notifications/broadcast', async r => {
      sent.push({ body: r.request().postDataJSON(), key: r.request().headers()['x-api-key'] });
      await r.fulfill({ status: 202, json: { queued: 3, failed: 0, total_users: 3 } });
    });
    await page.goto('/apps/billing-a?tab=notifications');
    await page.getByRole('button', { name: 'Create Notification', exact: true }).click();
    await page.getByRole('tab', { name: 'Broadcast', exact: true }).click();
    await page.locator('#broadcastChannel').click();
    await expect(page.getByRole('option', {name: 'WhatsApp (Upcoming)'})).toBeDisabled();
    await page.getByRole('option', {name: channel === 'sms' ? 'SMS' : 'Email', exact: true}).click();
    await page.locator('#broadcastTemplate').click();
    await page.getByRole('option', { name: 'Invoice reminder', exact: true }).click();
    await page.getByPlaceholder('payment_link', { exact: true }).fill('https://billing.example.invalid/invoice-a');
    await page.getByRole('button', { name: 'Send Broadcast', exact: true }).click();
    expect(sent).toHaveLength(0);
    await page.getByRole('button', { name: 'Yes, Broadcast', exact: true }).click();
    await expect.poll(() => sent.length).toBe(1);
    expect(sent[0].key).toBe('dashboard:billing-a');
    expect(discovery).toEqual([]);
    expect(sent[0].body.channel).toBe(channel);
    expect(sent[0].body.template_id).toBe('billing-reminder');
    expect(JSON.stringify(sent[0].body.data)).toContain('https://billing.example.invalid/invoice-a');
    expect(sent[0].body).not.toHaveProperty('user_ids');
    expect(sent[0].body).not.toHaveProperty('gateway_credentials');
  });
}

test('WhatsApp receipt failure and unknown admission remain distinct from payment state', async ({ page }) => {
  const fixture = await financialFixture(page);
  fixture.deliveries.forEach(row => { row.intent.channel = 'whatsapp'; });
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=invoices');
  await chooseBillingSection(page, 'Messages / receipts');
  await expect(page.getByText('Delivery needs review', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Retry message', exact: true }).nth(1)).toBeDisabled();
  await page.getByRole('button', { name: 'Retry message', exact: true }).first().click();
  await expect.poll(() => fixture.deliveries[0].status).toBe('pending');
  expect(fixture.invoices.find(row => row.id === 'paid')?.amount_paid_paisa).toBe(1180);
});
