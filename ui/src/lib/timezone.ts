/**
 * Timezone utilities using native Intl API (no external deps).
 */

// Milliseconds to add to a wall-clock reading to convert it to UTC.
function getTimezoneOffsetMs(date: Date, timeZone: string): number {
  const formatter = new Intl.DateTimeFormat('en-US', {
    timeZone,
    timeZoneName: 'longOffset',
  });
  const parts = formatter.formatToParts(date);
  const tzPart = parts.find((p) => p.type === 'timeZoneName')?.value || '';
  // Parse "GMT-4", "GMT+5:30", "GMT+05:30", "GMT-04:00"
  const match = tzPart.match(/GMT([+-])(\d{1,2}):?(\d{2})?/);
  if (!match) return 0;
  const sign = match[1] === '+' ? 1 : -1;
  const hours = parseInt(match[2], 10);
  const minutes = match[3] ? parseInt(match[3], 10) : 0;
  const totalMinutes = sign * (hours * 60 + minutes);
  // For "GMT-5", totalMinutes = -300. Local is 5h behind UTC, so UTC = local + 5h.
  return -totalMinutes * 60 * 1000; // ms to add to local (as if UTC) to get real UTC
}

/**
 * Convert a datetime string (YYYY-MM-DDTHH:mm or with seconds) representing LOCAL time
 * in the given timezone to an ISO UTC string.
 */
export function localInTimezoneToISO(datetimeLocal: string, timeZone: string): string | undefined {
  if (!datetimeLocal || !timeZone) return undefined;
  const parts = /^(\d{4})-(\d{2})-(\d{2})[T ](\d{2}):(\d{2})(?::(\d{2}))?$/.exec(datetimeLocal.trim());
  if (!parts) return undefined;
  const [year, month, day, hour, minute, second = 0] = parts.slice(1).map(v => Number(v ?? 0));
  const wall = Date.UTC(year, month - 1, day, hour, minute, second);
  const normalized = parts[1] + '-' + parts[2] + '-' + parts[3] + 'T' + parts[4] + ':' + parts[5] + ':' + (parts[6] ?? '00');
  if (new Date(wall).toISOString().slice(0, 19) !== normalized) return undefined;

  try {
    // Retain the old noon offset when valid, including for a repeated hour.
    // Around a clock change the chosen instant may have a different offset.
    let offset = getTimezoneOffsetMs(new Date(Date.UTC(year, month - 1, day, 12)), timeZone);
    for (let attempt = 0; attempt < 2; attempt++) {
      const instant = new Date(wall + offset);
      const actual = getTimezoneOffsetMs(instant, timeZone);
      if (actual === offset) return instant.toISOString();
      offset = actual;
    }
    // The clock skipped this local time. Never silently move a notification.
    return undefined;
  } catch {
    return undefined;
  }
}

/**
 * Return the current moment in the given timezone as "YYYY-MM-DDTHH:mm" (for datetime-local min).
 */
export function nowInTimezone(timeZone: string): string {
  return formatInTimezone(new Date(), timeZone);
}

/**
 * Format a UTC date (ISO string or Date) in the given timezone as "yyyy-MM-dd'T'HH:mm".
 */
export function formatInTimezone(utcDate: Date | string, timeZone: string): string {
  const d = typeof utcDate === 'string' ? new Date(utcDate) : utcDate;
  if (isNaN(d.getTime())) return '';
  try {
    const formatter = new Intl.DateTimeFormat('en-CA', {
      timeZone,
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: undefined,
      hourCycle: 'h23',
    });
    const parts = formatter.formatToParts(d);
    const get = (type: string) => parts.find((p) => p.type === type)?.value ?? '';
    const year = get('year');
    const month = get('month');
    const dayNum = get('day');
    const hour = get('hour');
    const minute = get('minute');
    return `${year}-${month}-${dayNum}T${hour.padStart(2, '0')}:${minute.padStart(2, '0')}`;
  } catch {
    return d.toISOString().slice(0, 16);
  }
}
