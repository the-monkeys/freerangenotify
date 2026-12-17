import type { Page } from '@playwright/test';
import { createRequire } from 'node:module';
import path from 'node:path';

const ui = path.resolve(__dirname, '../../ui');
const { build } = createRequire(path.join(ui, 'package.json'))('esbuild');
let bundle: Promise<string> | undefined;

// Serve only through Playwright interception. No compatibility route, API
// credentials, or provider SDK is added to the production dashboard.
export async function openWhatsAppComponents(page: Page) {
  const legacy = process.env.FRN_CHANNEL_LEGACY_IDS === '1';
  bundle ??= build({
    entryPoints: [path.join(__dirname, 'whatsapp-compat.tsx')],
    nodePaths: [path.join(ui, 'node_modules')],
    alias: { '@': path.join(ui, 'src') },
    jsx: 'automatic', bundle: true, write: false, minify: true,
    define: { 'import.meta.env': JSON.stringify({
      VITE_API_BASE_URL: '/v1',
      ...(legacy && { VITE_META_APP_ID: 'legacy-public-app', VITE_META_CONFIG_ID: 'legacy-public-signup' }),
    }) },
  }).then(({ outputFiles }) => outputFiles[0].text);
  const script = await bundle;
  await page.route('https://connect.facebook.net/**', route => route.abort());
  await page.route('**/compat/whatsapp.js', route => route.fulfill({ contentType: 'text/javascript', body: script }));
  await page.route('**/compat/whatsapp', route => route.fulfill({
    contentType: 'text/html', body: '<div id="root"></div><script src="/compat/whatsapp.js"></script>',
  }));
  await page.goto('/compat/whatsapp');
}
