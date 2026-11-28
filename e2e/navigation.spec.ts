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

test('short workspace drawer keeps all destinations and account controls reachable', async ({ page }) => {
  await page.setViewportSize({ width: 768, height: 320 });
  await billingFixture(page);
  await page.goto('/apps');
  await page.getByRole('button', { name: 'Open navigation', exact: true }).click();
  const drawer = page.getByRole('dialog', { name: 'Workspace navigation', exact: true });
  const billing = drawer.getByRole('link', { name: 'Billing & Licensing', exact: true });
  await billing.scrollIntoViewIfNeeded();
  await expect(billing).toBeInViewport({ ratio: 0.9 });
  await billing.click();
  await expect(page).toHaveURL(/\/billing$/);
  await expect(drawer).toBeHidden();
  await page.getByRole('button', { name: 'Open navigation', exact: true }).click();
  const account = drawer.getByRole('button', { name: /Billing review/ });
  await account.scrollIntoViewIfNeeded();
  await expect(account).toBeInViewport({ ratio: 0.9 });
  await expect(drawer.getByRole('button', { name: 'Close navigation', exact: true })).toBeInViewport({ ratio: 0.9 });
});

for (const path of ['/apps/billing-a', '/docs/getting-started']) test(`contextual collapse stays collapsed on ${path}`, async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await billingFixture(page);
  await page.goto(path);
  const sidebar = page.locator('[data-slot="sidebar"][data-state]');
  for (let repeat = 0; repeat < 2; repeat++) {
    await page.getByRole('button', { name: 'Collapse sidebar', exact: true }).click();
    await expect(sidebar).toHaveAttribute('data-state', 'collapsed');
    await expect(sidebar.locator('[data-slot="sidebar-gap"]')).toHaveCSS('width', '48px');
    await page.keyboard.press('Control+b');
    await expect(sidebar).toHaveAttribute('data-state', 'expanded');
  }
});

for (const path of ['/apps', '/apps/billing-a']) for (const width of [1280]) test(`collapsed sidebar has an accessible expand control at ${width}px on ${path}`, async ({ page }) => {
  await page.setViewportSize({ width, height: 900 });
  await billingFixture(page);
  await page.goto(path);
  await page.getByRole('button', { name: 'Collapse sidebar', exact: true }).click();
  const expand = page.getByRole('button', { name: 'Expand sidebar', exact: true });
  await expect(expand).toBeVisible();
  await expand.focus();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('button', { name: 'Collapse sidebar', exact: true })).toBeVisible();
});
