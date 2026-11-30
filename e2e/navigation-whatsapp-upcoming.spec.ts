import { test, expect, billingFixture } from './biz-billing/fixtures';

for (const width of [390, 768, 1280]) test(`WhatsApp stays visible and disabled at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 900 });
  const fixture = await billingFixture(page);
  await page.goto('/apps/billing-a?tab=overview&keep=1');
  if (width < 1024) {
    await page.getByRole('navigation', { name: 'Application navigation' }).getByRole('link', { name: 'More', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'More', exact: true })).toBeVisible();
  }
  const upcoming = page.getByRole('button', { name: 'WhatsApp — Upcoming', exact: true });
  await expect(upcoming).toBeVisible();
  await expect(upcoming).toBeDisabled();
  await expect(upcoming).toHaveAttribute('aria-disabled', 'true');
  await expect(upcoming).toContainText('Upcoming');
  await expect(page.locator('a[href*="tab=whatsapp"]')).toHaveCount(0);
  const before = page.url();
  await upcoming.evaluate(element => { (element as HTMLButtonElement).click(); (element as HTMLButtonElement).click(); });
  await page.keyboard.press('Enter');
  expect(page.url()).toBe(before);
  if (width < 1024) {
    await page.getByRole('textbox', { name: 'Find a tool', exact: true }).fill('upcoming');
    await expect(upcoming).toBeVisible();
    await page.keyboard.press('Tab');
    await expect(page.getByRole('link', { name: 'Billing & Licensing', exact: true })).toBeFocused();
    await page.getByRole('textbox', { name: 'Find a tool', exact: true }).fill('');
  } else {
    await page.getByRole('button', { name: 'Collapse sidebar', exact: true }).click();
    await expect(upcoming).toBeVisible();
    await expect(upcoming).toHaveAttribute('title', /upcoming feature/);
    await page.getByRole('button', { name: 'Expand sidebar', exact: true }).click();
  }
  await page.getByRole('link', { name: 'Settings', exact: true }).click();
  await expect(page).toHaveURL(/tab=settings/);
  const shortcut = page.getByRole('button', { name: 'WhatsApp tab (Upcoming)', exact: true });
  await expect(shortcut).toBeVisible();
  await expect(shortcut).toBeDisabled();
  await shortcut.evaluate(element => (element as HTMLButtonElement).click());
  await expect(page).toHaveURL(/tab=settings/);
  expect(new URL(page.url()).searchParams.get('keep')).toBe('1');
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

test('saved WhatsApp URLs preserve existing connection and SMS access', async ({ page }) => {
  const fixture = await billingFixture(page);
  await page.route('**/v1/**', async route => {
    const path = new URL(route.request().url()).pathname;
    if (path.includes('/channel-connections/')) {
      expect(route.request().method()).toBe('GET');
      const channel = path.endsWith('/sms') ? 'sms' : 'whatsapp';
      return route.fulfill({ json: { data: { id: `existing-${channel}`, channel, provider: 'twilio', credential_source: 'platform', account_id: `existing-${channel}`, sender_id: '+15550000000', readiness: 'ready', revision: 4, writes_enabled: true, secret_configured: {} } } });
    }
    if (path === '/v1/channel-capabilities') return route.fulfill({ json: { data: { meta: { manual: false, embedded: false } } } });
    if (path === '/v1/admin/whatsapp/billing-a/status') return route.fulfill({ json: { data: { connected: false } } });
    return route.fallback();
  });
  await page.goto('/apps/billing-a?tab=whatsapp&environment=default&keep=1');
  await expect(page.getByRole('heading', { name: 'WhatsApp — Upcoming', exact: true })).toBeVisible();
  await expect(page.getByTestId('connection-whatsapp').getByLabel('Account SID', { exact: true })).toHaveValue('existing-whatsapp');
  const sms = page.getByTestId('connection-sms');
  await expect(sms.getByLabel('Account SID', { exact: true })).toHaveValue('existing-sms');
  await expect(sms.getByRole('button', { name: 'Save connection', exact: true })).toBeEnabled();
  await expect(sms.getByRole('button', { name: 'Validate readiness', exact: true })).toBeEnabled();
  await page.reload();
  await expect(page.getByRole('heading', { name: 'WhatsApp — Upcoming', exact: true })).toBeVisible();
  await expect(sms.getByLabel('Account SID', { exact: true })).toHaveValue('existing-sms');
  expect(new URL(page.url()).searchParams.get('keep')).toBe('1');
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});
