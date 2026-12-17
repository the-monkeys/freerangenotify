import type { Page } from '@playwright/test';
import { test, expect, billingFixture } from './biz-billing/fixtures';

type App = { app_id: string; app_name: string; description: string; admin_user_id: string };
type Write = { key?: string; body: Record<string, unknown> };

async function appCreation(page: Page, options: { hold?: Promise<void>; holdFirst?: Promise<void>; holdThird?: Promise<void>; loseFirstResponse?: boolean; rejectFirst?: number } = {}) {
  await billingFixture(page);
  const apps: App[] = [], writes: Write[] = [];
  const receipts = new Map<string, App>();
  await page.route(/\/v1\/apps\/?(?:\?.*)?$/, async route => {
    const request = route.request();
    if (request.method() === 'GET') return route.fulfill({ json: { success: true, data: { applications: apps, total_count: apps.length, limit: 100, offset: 0 } } });
    if (request.method() !== 'POST') return route.abort();
    const write = { key: request.headers()['idempotency-key'], body: request.postDataJSON() };
    writes.push(write);
    const attempt = writes.length;
    await options.hold;
    if (attempt === 1) await options.holdFirst;
    if (attempt === 3) await options.holdThird;
    if (options.rejectFirst && attempt === 1) return route.fulfill({ status: options.rejectFirst, json: { error: 'Creation rejected' } });
    let app = write.key ? receipts.get(write.key) : undefined;
    if (!app) {
      app = { app_id: `app-${apps.length + 1}`, app_name: write.body.app_name, description: write.body.description, admin_user_id: 'owner' };
      apps.push(app);
      if (write.key) receipts.set(write.key, app);
    }
    if ((options.loseFirstResponse && attempt === 1) || (options.holdThird && attempt === 3)) return route.abort('connectionreset');
    return route.fulfill({ status: 201, json: { success: true, data: app } });
  });
  await page.goto('/apps');
  await page.getByRole('button', { name: '+ New Application', exact: true }).click();
  await page.getByLabel('Application Name', { exact: true }).fill('Aarav Textiles');
  await page.getByLabel('Description', { exact: true }).fill('Customer billing');
  return { apps, writes };
}

for (const width of [390, 768, 1280]) test(`application double-click submits once and locks the draft at ${width}px`, async ({ page }) => {
  await page.setViewportSize({ width, height: 900 });
  let release!: () => void;
  const hold = new Promise<void>(resolve => { release = resolve; });
  const fixture = await appCreation(page, { hold });
  try {
    await page.getByRole('button', { name: 'Create Application', exact: true }).dblclick();
    await expect.poll(() => fixture.writes.length).toBe(1);
    await expect(page.getByRole('button', { name: 'Creating application…', exact: true })).toBeDisabled();
    await expect(page.getByLabel('Application Name', { exact: true })).toBeDisabled();
    await expect(page.getByRole('button', { name: 'Cancel', exact: true })).toBeDisabled();
    expect(fixture.writes[0].key).toMatch(/^[a-f0-9-]{36}$/);
  } finally { release(); }
  await expect(page.getByRole('heading', { name: 'Aarav Textiles', exact: true })).toHaveCount(1);
  expect(fixture.writes).toHaveLength(1);
});

test('retry after a lost creation response reuses the same operation', async ({ page }) => {
  const fixture = await appCreation(page, { loseFirstResponse: true });
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect.poll(() => fixture.writes.length).toBe(1);
  await expect(page.getByRole('button', { name: /^(Create Application|Retry creation)$/ })).toBeEnabled();
  await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Aarav Textiles');
  await page.getByRole('button', { name: /^(Create Application|Retry creation)$/ }).click();
  await expect(page.getByRole('heading', { name: 'Aarav Textiles', exact: true })).toHaveCount(1);
  expect(fixture.writes).toHaveLength(2);
  expect(fixture.writes[0].key).toBeTruthy();
  expect(fixture.writes[1].key).toBe(fixture.writes[0].key);
  expect(fixture.apps).toHaveLength(1);
});

test('reload restores an unresolved application creation without a new key', async ({ page }) => {
  const fixture = await appCreation(page, { loseFirstResponse: true });
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect.poll(() => fixture.writes.length).toBe(1);
  await expect(page.getByRole('button', { name: /^(Create Application|Retry creation)$/ })).toBeEnabled();
  await page.reload();
  await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Aarav Textiles');
  await page.getByRole('button', { name: /^(Create Application|Retry creation)$/ }).click();
  await expect(page.getByRole('heading', { name: 'Aarav Textiles', exact: true })).toHaveCount(1);
  expect(fixture.writes).toHaveLength(2);
  expect(fixture.writes[1].key).toBe(fixture.writes[0].key);
  expect(fixture.apps).toHaveLength(1);
});

test('an unknown creation outcome keeps its original details locked', async ({ page }) => {
  const fixture = await appCreation(page, { loseFirstResponse: true });
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect.poll(() => fixture.writes.length).toBe(1);
  await expect(page.getByRole('button', { name: /^(Create Application|Retry creation)$/ })).toBeEnabled();
  await expect(page.getByLabel('Application Name', { exact: true })).toBeDisabled();
  await expect(page.getByLabel('Description', { exact: true })).toBeDisabled();
  await expect(page.getByRole('button', { name: 'Cancel', exact: true })).toBeDisabled();
  await page.getByRole('button', { name: /^(Create Application|Retry creation)$/ }).click();
  await expect(page.getByRole('heading', { name: 'Aarav Textiles', exact: true })).toHaveCount(1);
});

test('a deliberate new creation uses a fresh operation key', async ({ page }) => {
  const fixture = await appCreation(page);
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Aarav Textiles', exact: true })).toHaveCount(1);
  await page.getByRole('button', { name: '+ New Application', exact: true }).click();
  await page.getByLabel('Application Name', { exact: true }).fill('Aarav Tailoring');
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Aarav Tailoring', exact: true })).toHaveCount(1);
  expect(fixture.writes).toHaveLength(2);
  expect(fixture.writes[0].key).toBeTruthy();
  expect(fixture.writes[1].key).not.toBe(fixture.writes[0].key);
  expect(fixture.apps).toHaveLength(2);
});

test('validation rejection allows a corrected creation with a fresh key', async ({ page }) => {
  const fixture = await appCreation(page, { rejectFirst: 400 });
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect(page.getByLabel('Application Name', { exact: true })).toBeEnabled();
  await page.getByLabel('Application Name', { exact: true }).fill('Aarav Tailoring');
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Aarav Tailoring', exact: true })).toHaveCount(1);
  expect(fixture.writes).toHaveLength(2);
  expect(fixture.writes[1].key).not.toBe(fixture.writes[0].key);
  expect(fixture.apps).toHaveLength(1);
});

test('a permission rejection allows a corrected personal creation', async ({ page }) => {
  const fixture = await appCreation(page, { rejectFirst: 403 });
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect(page.getByLabel('Application Name', { exact: true })).toBeEnabled();
  await expect(page.getByRole('button', { name: 'Cancel', exact: true })).toBeEnabled();
  await page.getByLabel('Application Name', { exact: true }).fill('Aarav Tailoring');
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Aarav Tailoring', exact: true })).toHaveCount(1);
  expect(fixture.apps).toHaveLength(1);
});

test('a late response cannot discard a newer pending creation', async ({ page }) => {
  let releaseFirst!: () => void, releaseThird!: () => void;
  const holdFirst = new Promise<void>(resolve => { releaseFirst = resolve; });
  const holdThird = new Promise<void>(resolve => { releaseThird = resolve; });
  const fixture = await appCreation(page, { holdFirst, holdThird });
  try {
    await page.getByRole('button', { name: 'Create Application', exact: true }).click();
    await expect.poll(() => fixture.writes.length).toBe(1);
    // Change routes within the same document while the first request is pending.
    await page.evaluate(() => { history.pushState({}, '', '/docs/getting-started'); dispatchEvent(new PopStateEvent('popstate')); });
    await expect(page.getByLabel('Application Name', { exact: true })).toHaveCount(0);
    await page.evaluate(() => { history.pushState({}, '', '/apps'); dispatchEvent(new PopStateEvent('popstate')); });
    await page.getByRole('button', { name: 'Retry creation', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'Aarav Textiles', exact: true })).toHaveCount(1);
    await page.getByRole('button', { name: '+ New Application', exact: true }).click();
    await page.getByLabel('Application Name', { exact: true }).fill('Aarav Tailoring');
    await page.getByRole('button', { name: 'Create Application', exact: true }).click();
    await expect.poll(() => fixture.writes.length).toBe(3);
    const lateResponse = page.waitForResponse(response => response.request().method() === 'POST' && response.url().includes('/v1/apps'));
    releaseFirst();
    await (await lateResponse).finished();
    releaseThird();
    await expect(page.getByRole('button', { name: 'Retry creation', exact: true })).toBeEnabled();
    await page.reload();
    await expect(page.getByLabel('Application Name', { exact: true })).toHaveValue('Aarav Tailoring');
    await page.getByRole('button', { name: 'Retry creation', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'Aarav Tailoring', exact: true })).toHaveCount(1);
    expect(fixture.writes[3].key).toBe(fixture.writes[2].key);
    expect(fixture.apps).toHaveLength(2);
  } finally { releaseFirst(); releaseThird(); }
});

test('unavailable retry storage prevents an unsafe creation request', async ({ page }) => {
  await page.addInitScript(() => {
    const setItem = Storage.prototype.setItem;
    Storage.prototype.setItem = function (key, value) {
      if (key.startsWith('frn:application-creation:')) throw new Error('Fixture storage unavailable');
      setItem.call(this, key, value);
    };
  });
  const fixture = await appCreation(page);
  await page.getByRole('button', { name: 'Create Application', exact: true }).click();
  await expect(page.getByText('This browser could not keep your application draft safe for retries. Allow browser storage and try again.')).toBeVisible();
  await expect(page.getByLabel('Application Name', { exact: true })).toBeEnabled();
  expect(fixture.writes).toHaveLength(0);
});
