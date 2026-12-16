import type { StepConfig } from '../types';

const units: Record<string, bigint> = {
    ns: 1n, us: 1000n, 'µs': 1000n, 'μs': 1000n,
    ms: 1000000n, s: 1000000000n, m: 60000000000n, h: 3600000000000n,
};
const maxDuration = 9223372036854775807n;

// Match Go's positive ParseDuration range, including fractional truncation to ns.
export function isPositiveWorkflowWindow(value: string): boolean {
    return validDuration(value, false);
}

// Existing immediate delays must remain editable. New waits use a positive time.
export function isValidWorkflowDelay(value: string, original?: string): boolean {
    return validDuration(value, value === original);
}

function validDuration(value: string, allowImmediate: boolean): boolean {
    if (!value || value.length > 256) return false;
    const negative = value.startsWith('-');
    if (negative && !allowImmediate) return false;
    const source = negative || value.startsWith('+') ? value.slice(1) : value;
    if (!source) return false;
    if (source === '0') return allowImmediate;
    const limit = negative ? maxDuration + 1n : maxDuration;
    const segment = /(\d+(?:\.\d*)?|\.\d+)(ns|us|µs|μs|ms|s|m|h)/gy;
    let total = 0n;
    let cursor = 0;
    while (cursor < source.length) {
        segment.lastIndex = cursor;
        const match = segment.exec(source);
        if (!match) return false;
        const [whole, fraction = ''] = match[1].split('.');
        const unit = units[match[2]];
        total += BigInt(whole || '0') * unit;
        if (fraction) total += BigInt(fraction) * unit / (10n ** BigInt(fraction.length));
        if (total > limit) return false;
        cursor = segment.lastIndex;
    }
    return allowImmediate || total > 0n;
}

export function isValidWorkflowDigest(config: StepConfig): boolean {
    const cap = config.max_batch ?? 0;
    return !!config.digest_key?.trim() && isPositiveWorkflowWindow(config.window || '')
        && Number.isSafeInteger(cap) && cap >= 0;
}
