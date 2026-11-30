import { test, expect } from './biz-billing/fixtures';
import { templateVersionFixture } from './fixtures/template-versions';

test('saving a version adopts the returned active ID and never edits the saved snapshot', async ({ page }) => {
  const fixture = await templateVersionFixture(page);
  await page.goto('/apps/billing-a?tab=templates');
  let row = page.getByRole('article', { name: 'existing_invoice', exact: true });
  await row.getByRole('button', { name: 'Details', exact: true }).click();
  await row.getByRole('button', { name: 'Save Version', exact: true }).click();
  await expect(row.getByText('v8', { exact: true })).toBeVisible();
  const details = row.getByRole('button', { name: 'Details', exact: true });
  if (await details.isVisible()) await details.click();
  await expect(row.getByText('active-v8', { exact: true })).toBeVisible();
  await row.getByRole('button', { name: 'Edit', exact: true }).click();
  await page.getByRole('textbox', { name: 'Template HTML source', exact: true }).fill('<p>Updated {{.customer_name}}</p>');
  await page.getByRole('button', { name: 'Update Template', exact: true }).click();
  await expect(page.getByRole('textbox', { name: 'Template HTML source', exact: true })).toHaveCount(0);
  expect(fixture.updates).toEqual(['/v1/templates/active-v8']);
  expect(fixture.snapshots[0].body).toBe(fixture.original.body);
});
