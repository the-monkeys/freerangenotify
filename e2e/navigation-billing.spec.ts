import { test, expect, billingFixture } from './biz-billing/fixtures';

const sections = [
  ['setup', 'Setup'], ['overview', 'Overview'], ['catalog', 'Catalog'], ['subscriptions', 'Subscriptions'],
  ['invoices', 'Invoices'], ['payments', 'Payments'], ['deliveries', 'Messages / receipts'],
  ['settings', 'Business settings'], ['advanced', 'Advanced'],
] as const;

for (const width of [390, 768]) test(`billing section picker keeps every section reachable at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 640 });
  const fixture = await billingFixture(page, { role: 'viewer' });
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=setup&environment=default&keep=1');
  const picker = page.getByRole('button', { name: 'Choose billing section', exact: true });
  for (const [value, label] of sections) {
    await picker.click();
    const sheet = page.getByRole('dialog', { name: 'Billing sections' });
    await expect(sheet.getByRole('button').filter({ hasText: /^(Setup|Overview|Catalog|Subscriptions|Invoices|Payments|Messages \/ receipts|Business settings|Advanced)$/ })).toHaveCount(9);
    await sheet.getByRole('button', { name: label, exact: true }).click();
    await expect(sheet).toBeHidden();
    await expect(picker).toContainText(label);
    expect(new URL(page.url()).searchParams.get('billing_view')).toBe(value);
    expect(new URL(page.url()).searchParams.get('environment')).toBe('default');
    expect(new URL(page.url()).searchParams.get('keep')).toBe('1');
    await expect(page.getByText('Read-only billing access', { exact: true })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  }
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

test('billing picker history closes first and section selections remain navigable', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=catalog');
  const picker = page.getByRole('button', { name: 'Choose billing section', exact: true });
  const sheet = page.getByRole('dialog', { name: 'Billing sections' });
  await picker.click();
  await page.goBack();
  await expect(sheet).toBeHidden();
  await page.goForward();
  await expect(sheet).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(sheet).toBeHidden();
  await expect(picker).toBeFocused();
  await picker.click();
  await sheet.getByRole('button', { name: 'Invoices', exact: true }).click();
  await expect(picker).toContainText('Invoices');
  await page.goBack();
  await expect(picker).toContainText('Catalog');
  await expect(sheet).toBeHidden();
});

test('billing section selection protects unsaved settings and does not create duplicate page entries', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 640 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=settings');
  await page.getByLabel('Business name', { exact: true }).fill('Unsaved clinic');
  const picker = page.getByRole('button', { name: 'Choose billing section', exact: true });
  await picker.click();
  const sheet = page.getByRole('dialog', { name: 'Billing sections' });
  page.once('dialog', dialog => dialog.dismiss());
  await sheet.getByRole('button', { name: 'Invoices', exact: true }).click();
  await expect(sheet).toBeVisible();
  await sheet.getByRole('button', { name: 'Business settings', exact: true }).click();
  await expect(sheet).toBeHidden();
  await expect(page.getByLabel('Business name', { exact: true })).toHaveValue('Unsaved clinic');
  const history = await page.evaluate(() => window.history.length);
  await picker.click();
  await sheet.getByRole('button', { name: 'Business settings', exact: true }).click();
  expect(await page.evaluate(() => window.history.length)).toBeLessThanOrEqual(history + 1);
});

for (const width of [1100, 1920, 2089]) test(`desktop billing exposes every section in one click at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 1000 });
  const fixture = await billingFixture(page, { role: 'viewer' });
  await page.goto('/apps/billing-a?tab=biz-billing&environment=default&keep=1');
  const navigation = page.getByRole('navigation', { name: 'Business billing sections', exact: true });
  await expect(navigation.getByRole('button')).toHaveCount(9);
  await expect(page.getByRole('button', { name: 'Choose billing section', exact: true })).toHaveCount(0);
  for (const [value, label] of sections) {
    const destination = navigation.getByRole('button', { name: label, exact: true });
    await expect(destination).toBeVisible();
    await destination.click();
    await expect(destination).toHaveAttribute('aria-current', 'page');
    expect(new URL(page.url()).searchParams.get('billing_view') ?? 'setup').toBe(value);
    expect(new URL(page.url()).searchParams.get('environment')).toBe('default');
    expect(new URL(page.url()).searchParams.get('keep')).toBe('1');
    await expect(page.getByRole('dialog', { name: 'Billing sections' })).toHaveCount(0);
    await expect(page.getByText('Read-only billing access', { exact: true })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  }
  await page.goBack();
  await expect(navigation.getByRole('button', { name: 'Business settings', exact: true })).toHaveAttribute('aria-current', 'page');
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});

for (const width of [390, 768, 1280]) test(`advanced billing keeps its header stationary when panels change height at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 844 });
  await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=advanced');
  // Reproduce the classic scrollbar used on Windows, including on CI hosts.
  await page.addStyleTag({ content: '::-webkit-scrollbar { width: 17px; }' });
  await expect(page.getByText('No estimates.', { exact: true })).toBeVisible();
  const heading = page.getByRole('heading', { name: 'Business billing', exact: true });
  const reference = await heading.boundingBox();
  for (const name of ['Operations', 'Insights', 'Sales']) {
    await page.getByRole('button', { name, exact: true }).click();
    await expect(page.getByRole('button', { name, exact: true })).toHaveAttribute('data-variant', 'default');
    if (name === 'Insights') await expect(page.getByText('Tax summary', { exact: true })).toBeVisible();
    await expect.poll(async () => {
      const bounds = await heading.boundingBox();
      return Math.abs(bounds!.width - reference!.width);
    }).toBeLessThan(1);
    const bounds = await heading.boundingBox();
    expect(Math.abs(bounds!.x - reference!.x)).toBeLessThan(1);
    expect(Math.abs(bounds!.y - reference!.y)).toBeLessThan(1);
  }
});

test('advanced billing keeps the current panel visible while the next panel code loads', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await billingFixture(page);
  let release!: () => void;
  const held = new Promise<void>(resolve => { release = resolve; });
  let requested = false;
  await page.route(/\/assets\/BizBillingOpsPanel-[^/?]+\.js(?:\?.*)?$/, async route => {
    requested = true;
    await held;
    await route.continue();
  });
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=advanced');
  await expect(page.getByText('No estimates.', { exact: true })).toBeVisible();
  const region = page.getByRole('region', { name: 'Business billing', exact: true });
  const before = await region.boundingBox();
  await page.getByRole('button', { name: 'Operations', exact: true }).click();
  try {
    await expect.poll(() => requested).toBe(true);
    for (const name of ['Sales', 'Operations', 'Insights']) await expect(page.getByRole('button', { name, exact: true })).toBeVisible();
    await expect(page.getByText('No estimates.', { exact: true })).toBeVisible();
    await expect(region.getByRole('button', { name: 'Refresh', exact: true })).toBeDisabled();
    const during = await region.boundingBox();
    expect(Math.abs(during!.height - before!.height)).toBeLessThan(1);
    expect(Math.abs(during!.width - before!.width)).toBeLessThan(1);
  } finally {
    release();
  }
  await expect(page.getByRole('button', { name: 'Operations', exact: true })).toHaveAttribute('data-variant', 'default');
  await expect(page.getByRole('tab', { name: 'Contracts', exact: true })).toBeVisible();
});

test('advanced billing tabs stay inside their panel and remain keyboard reachable on a small phone', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 844 });
  const fixture = await billingFixture(page);
  await page.goto('/apps/billing-a?tab=biz-billing&billing_view=advanced');
  const region = page.getByRole('region', { name: 'Business billing', exact: true });
  for (const [section, first, last] of [['Sales', 'Estimates', 'Retainers'], ['Operations', 'Contracts', 'Connectors'], ['Insights', 'Analytics', 'Customer']]) {
    await page.getByRole('button', { name: section, exact: true }).click();
    const firstTab = region.getByRole('tab', { name: first, exact: true });
    await expect(firstTab).toBeVisible();
    const panel = await region.locator('fieldset').boundingBox();
    const tabs = await region.getByRole('tablist').boundingBox();
    expect(tabs!.x).toBeGreaterThanOrEqual(panel!.x - 1);
    expect(tabs!.x + tabs!.width).toBeLessThanOrEqual(panel!.x + panel!.width + 1);
    await firstTab.click();
    await firstTab.press('End');
    await expect(region.getByRole('tab', { name: last, exact: true })).toBeFocused();
    await expect(region.getByRole('tab', { name: last, exact: true })).toHaveAttribute('aria-selected', 'true');
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  }
  expect(fixture.writes.filter(write => write.path !== '/admin/sse/token')).toHaveLength(0);
});
