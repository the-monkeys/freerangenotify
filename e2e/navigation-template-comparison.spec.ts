import { test, expect } from './biz-billing/fixtures';
import { templateVersionFixture } from './fixtures/template-versions';

test('Compare loads the selected template versions without first opening History', async ({ page }) => {
  const fixture = await templateVersionFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  const row = page.getByRole('article', { name: 'existing_invoice', exact: true });
  await row.getByRole('button', { name: 'Details', exact: true }).click();
  await row.getByRole('button', { name: 'Compare', exact: true }).click();
  await page.getByRole('combobox', { name: 'From version', exact: true }).click();
  await expect(page.getByRole('option', { name: 'v6', exact: true })).toBeVisible();
  await page.getByRole('option', { name: 'v6', exact: true }).click();
  await page.getByRole('combobox', { name: 'To version', exact: true }).click();
  await page.getByRole('option', { name: 'v7', exact: true }).click();
  await page.getByRole('button', { name: 'Compare', exact: true }).and(page.locator('[data-variant="default"]')).click();
  await expect(page.getByText('body', { exact: true })).toBeVisible();
  await expect(page.getByText('- Old source', { exact: true })).toBeVisible();
  await expect(page.getByText('+ New source', { exact: true })).toBeVisible();
  expect(fixture.versionReads).toEqual(['/v1/templates/billing-a/existing_invoice/versions']);
  expect(fixture.updates).toHaveLength(0);
});
