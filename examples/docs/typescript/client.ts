import { FreeRangeNotify } from '@freerangenotify/sdk';

// Backend only. Supply your saved app ID and secret from server configuration.
export async function sendWelcome(apiKey: string, appId: string, baseURL: string) {
 const client = new FreeRangeNotify(apiKey, { baseURL });
 const user = await client.users.create({ email:'alice@example.test', external_id:'alice' });
 const template = await client.templates.create({ app_id:appId, name:'welcome_email', channel:'email', subject:'Welcome', body:'Hello {{.name}}', variables:['name'], locale:'en' });
 return client.notifications.send({ user_id:user.user_id, template_id:template.id, channel:'email', data:{name:'Alice'} });
}

// Browser: each lease comes from your authenticated backend. No app key here.
// getToken must return a new token for the same authorized subscriber scope.
export function listen(baseURL: string, getToken: () => Promise<{sse_token: string; expires_in: number}>) {
 let stopped = false;
 let stream: EventSource | null = null;
 let timer: ReturnType<typeof setTimeout> | undefined;
 const clearTimer = () => { if (timer !== undefined) clearTimeout(timer); timer = undefined; };
 const closeStream = () => { stream?.close(); stream = null; };
 const schedule = (delay: number) => { clearTimer(); if (!stopped) timer = setTimeout(() => { timer = undefined; void connect(); }, delay); };
 const connect = async () => {
  if (stopped) return;
  clearTimer(); closeStream();
  try {
   const lease = await getToken();
   if (stopped) return;
   if (!lease.sse_token || !Number.isFinite(lease.expires_in) || lease.expires_in <= 0) throw new Error('Invalid SSE lease');
   const url = new URL(baseURL.replace(/\/+$/, '') + '/sse');
   url.searchParams.set('sse_token', lease.sse_token);
   const current = new EventSource(url);
   stream = current;
   current.addEventListener('notification', event => {
    if (stopped || stream !== current) return;
    try { console.log(JSON.parse(event.data)); } catch { console.log(event.data); }
   });
   current.onerror = () => {
    if (stopped || stream !== current) return;
    closeStream(); // Do not let EventSource retry the expired token URL.
    schedule(1000);
   };
   schedule(Math.min(2147483647, Math.max(1, Math.floor(lease.expires_in * 900))));
  } catch { if (!stopped) schedule(1000); }
 };
 void connect();
 return () => { stopped = true; clearTimer(); closeStream(); };
}
