import { test, expect, billingFixture } from './biz-billing/fixtures';

for (const width of [390, 768, 1280]) {
  test(`overview opens without the retired organization dependency at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await billingFixture(page);
    let organizationReads = 0;
    let release!: () => void;
    const organizationResponse = new Promise<void>(resolve => { release = resolve; });
    await page.route('**/v1/tenants', async route => {
      organizationReads++;
      await organizationResponse;
      await route.fulfill({ json: { success: true, data: [] } });
    });
    try {
      await page.goto('/apps/billing-a');
      await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Billing Business');
      await expect(page.getByLabel('Description', { exact: true })).toBeVisible();
      await expect(page.getByRole('combobox', { name: 'Organization', exact: true })).toHaveCount(0);
      expect(organizationReads).toBe(0);
    } finally {
      release();
    }
  });
}

test('saving overview preserves an existing organization assignment without resubmitting it', async ({ page }) => {
  await billingFixture(page);
  const existing = { app_id: 'billing-a', app_name: 'Linked Business', description: 'Existing description', tenant_id: 'existing-organization', api_key: 'dashboard:billing-a', admin_user_id: 'owner', settings: {} };
  const updates: Record<string, unknown>[] = [];
  await page.route('**/v1/apps/billing-a', async route => {
    if (route.request().method() === 'PUT') {
      const body = route.request().postDataJSON();
      updates.push(body);
      Object.assign(existing, body);
    }
    await route.fulfill({ json: { success: true, data: existing } });
  });
  await page.goto('/apps/billing-a');
  await page.getByLabel('Application Name', { exact: true }).fill('Renamed Business');
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await expect(page.getByText('Application updated successfully!', { exact: true })).toBeVisible();
  expect(updates).toHaveLength(1);
  expect(updates[0]).not.toHaveProperty('tenant_id');
  expect(existing.tenant_id).toBe('existing-organization');
  await page.reload();
  await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Renamed Business');
  expect(existing.tenant_id).toBe('existing-organization');
});
