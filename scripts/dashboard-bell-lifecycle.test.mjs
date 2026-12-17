import assert from 'node:assert/strict';
import test from 'node:test';
import { loadUI, React, renderToStaticMarkup, MemoryRouter } from './ui-render-helper.mjs';

const router = { useNavigate: () => () => {} };
const flush = async () => { for (let i = 0; i < 6; i++) await Promise.resolve(); };

test('signed-in homepage mounts a single notification bell for all widths', () => {
  const Header = loadUI('components/Header.tsx', {
    '../contexts/AuthContext': { useAuth: () => ({ isAuthenticated: true, user: { user_id: 'owner' } }) },
    './NotificationBell': { NotificationBell: () => React.createElement('span', null, 'bell-probe') },
    './UserAvatarMenu': { default: () => null, __esModule: true },
    './ui/logo': { default: () => null, __esModule: true },
  }).default;
  const html = renderToStaticMarkup(React.createElement(MemoryRouter, null, React.createElement(Header)));
  assert.equal(html.split('bell-probe').length - 1, 1);
});

function mount(getToken) {
  const timers = new Map(), effects = [], streams = [], visible = new Set();
  const state = { streams, timers, tokens: 0, reads: 0, lists: 0 };
  const api = {
    async createDashboardSSEToken() {
      state.tokens++;
      return getToken ? getToken() : { sse_token: 'local', expires_in: 900 };
    },
    async getUnreadCount() { state.reads++; return 2; },
    async listNotifications() { state.lists++; return { notifications: [] }; },
  };
  const hooks = {
    ...React, useRef: current => ({ current }), useEffect: effect => effects.push(effect),
    useState: value => [value, () => {}], useCallback: fn => fn,
  };
  const { NotificationBell } = loadUI('components/NotificationBell.tsx', {
    react: hooks, 'react-router-dom': router, '../services/api': { adminAPI: api, buildApiUrl: path => path },
    './ui/dropdown-menu': {},
  }, {
    document: {
      visibilityState: 'visible',
      addEventListener: (_, fn) => visible.add(fn),
      removeEventListener: (_, fn) => visible.delete(fn),
    },
    EventSource: class {
      constructor() { streams.push(this); }
      addEventListener(name, listener) { this[name] = listener; }
      close() { this.closed = true; }
    },
    setTimeout(fn, delay) { timers.set(fn, delay); return fn; },
    clearTimeout(fn) { timers.delete(fn); },
  });
  NotificationBell({ isAuthenticated: true });
  const cleanup = effects.map(effect => effect());
  state.unmount = () => cleanup.forEach(fn => fn?.());
  state.visible = () => visible.forEach(fn => fn());
  return state;
}

test('leaving while the stream token is pending cannot open an orphan stream', async () => {
  let resolve;
  const pending = new Promise(r => { resolve = r; });
  const s = mount(() => pending);
  assert.equal(s.tokens, 1);
  s.unmount();
  resolve({ sse_token: 'delayed', expires_in: 900 });
  await flush();
  assert.equal(s.streams.length, 0);
  assert.equal(s.timers.size, 0);
});

test('leaving during reconnect cancels the pending retry', async () => {
  const s = mount();
  await flush();
  const current = s.streams[0];
  current.onerror();
  assert.equal(current.closed, true);
  assert.ok([...s.timers.values()].includes(5000));
  s.unmount();
  assert.equal(s.timers.size, 0);
});

test('normal connection fetches count once, still refreshing on delivery or visibility', async () => {
  const s = mount();
  await flush();
  const current = s.streams[0];
  current.connected();
  assert.equal(s.reads, 1);
  current.notification();
  assert.equal(s.lists, 1);
  s.visible();
  assert.equal(s.reads, 3);
  s.unmount();
  current.notification();
  s.visible();
  assert.equal(s.reads, 3);
  assert.equal(current.closed, true);
  assert.equal(s.timers.size, 0);
});

test('offline stream still displays the count and retains the longer token retry', async () => {
  const s = mount(() => Promise.reject(new Error('offline')));
  await flush();
  for (const [fn, delay] of s.timers) {
    if (delay <= 1500) { s.timers.delete(fn); fn(); }
  }
  assert.equal(s.reads, 1);
  assert.deepEqual([...s.timers.values()], [10000]);
  s.unmount();
  assert.equal(s.timers.size, 0);
});
