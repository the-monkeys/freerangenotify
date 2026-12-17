export interface SSELease {
  sse_token: string;
  expires_in: number;
}

interface ScopedSSEOptions {
  getToken: () => Promise<SSELease>;
  urlForToken: (token: string) => string;
  createSource?: (url: string) => EventSource;
  onConnecting?: () => void;
  onURL?: (url: string) => void;
  onConnected?: (event: MessageEvent) => void;
  onNotification?: (event: MessageEvent) => void;
  onError?: () => void;
  streamRetryMs?: number;
  tokenRetryMs?: number;
}

// One immutable recipient scope, one token request, one stream and one timer.
// Closing also invalidates token requests that are still awaiting a response.
export function startScopedSSE(options: ScopedSSEOptions): () => void {
  let closed = false;
  let inFlight = false;
  let source: EventSource | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const clearTimer = () => {
    if (timer !== undefined) clearTimeout(timer);
    timer = undefined;
  };
  const closeSource = () => {
    source?.close();
    source = null;
  };
  const schedule = (delay: number) => {
    clearTimer();
    if (!closed) timer = setTimeout(() => { timer = undefined; void connect(); }, delay);
  };
  const connect = async () => {
    if (closed || inFlight) return;
    clearTimer();
    closeSource();
    options.onConnecting?.();
    options.onURL?.('');
    inFlight = true;
    try {
      const lease = await options.getToken();
      if (closed) return;
      if (!lease.sse_token || !Number.isFinite(lease.expires_in) || lease.expires_in <= 0) {
        throw new Error('Invalid SSE lease');
      }
      const url = options.urlForToken(lease.sse_token);
      const current = (options.createSource ?? (value => new EventSource(value)))(url);
      source = current;
      options.onURL?.(url);
      const active = () => !closed && source === current;
      current.addEventListener('connected', event => {
        if (active()) options.onConnected?.(event);
      });
      current.addEventListener('notification', event => {
        if (active()) options.onNotification?.(event);
      });
      current.onerror = () => {
        if (!active()) return;
        closeSource(); // Disable native reconnection with the old capability URL.
        options.onConnecting?.();
        options.onURL?.('');
        schedule(options.streamRetryMs ?? 1000);
      };
      // Renew before expiry. Error recovery replaces this same timer.
      schedule(Math.min(2147483647, Math.max(1, Math.floor(lease.expires_in * 900))));
    } catch {
      if (!closed) {
        closeSource();
        options.onURL?.('');
        options.onError?.();
        schedule(options.tokenRetryMs ?? 1000);
      }
    } finally {
      inFlight = false;
    }
  };
  void connect();
  return () => { closed = true; clearTimer(); closeSource(); };
}
