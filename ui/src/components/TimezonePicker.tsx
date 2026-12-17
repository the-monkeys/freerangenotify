import React, { useState, useMemo, useCallback } from 'react';
import { Input } from './ui/input';
import { Popover, PopoverContent, PopoverTrigger } from './ui/popover';
import { Button } from './ui/button';
import { ChevronDown, Search } from 'lucide-react';
import { cn } from '../lib/utils';

// Comprehensive list of IANA timezones (fallback when Intl.supportedValuesOf is unavailable)
const FALLBACK_TIMEZONES = [
    'UTC', 'Africa/Cairo', 'Africa/Johannesburg', 'Africa/Lagos', 'Africa/Nairobi',
    'America/Chicago', 'America/Denver', 'America/Los_Angeles', 'America/New_York',
    'America/Phoenix', 'America/Sao_Paulo', 'America/Toronto', 'America/Vancouver',
    'Asia/Bangkok', 'Asia/Dubai', 'Asia/Hong_Kong', 'Asia/Jakarta', 'Asia/Jerusalem',
    'Asia/Kolkata', 'Asia/Seoul', 'Asia/Shanghai', 'Asia/Singapore', 'Asia/Tokyo',
    'Australia/Melbourne', 'Australia/Perth', 'Australia/Sydney',
    'Europe/Amsterdam', 'Europe/Berlin', 'Europe/Brussels', 'Europe/London',
    'Europe/Moscow', 'Europe/Paris', 'Europe/Rome', 'Europe/Stockholm', 'Europe/Zurich',
    'Pacific/Auckland', 'Pacific/Fiji', 'Pacific/Honolulu', 'Pacific/Guam',
];

function getTimezones(): string[] {
    if (typeof Intl !== 'undefined' && 'supportedValuesOf' in Intl) {
        try {
            return (Intl as any).supportedValuesOf('timeZone');
        } catch {
            return FALLBACK_TIMEZONES;
        }
    }
    return FALLBACK_TIMEZONES;
}

// Some browsers omit UTC and list only one of the two supported India IDs.
// Keep saved values selectable without rewriting an existing schedule.
const TIMEZONES = Array.from(new Set(['UTC', ...getTimezones(), 'Asia/Kolkata', 'Asia/Calcutta']));

function formatTimezoneLabel(tz: string): string {
    try {
        const now = new Date();
        const formatter = new Intl.DateTimeFormat('en-US', {
            timeZone: tz,
            timeZoneName: 'short',
            hour: '2-digit',
            minute: '2-digit',
            hour12: false,
        });
        const parts = formatter.formatToParts(now);
        const tzName = parts.find(p => p.type === 'timeZoneName')?.value || tz;
        return tzName === tz ? tz : `${tz} (${tzName})`;
    } catch {
        return tz;
    }
}

function normalizeSearch(text: string): string {
    return text.trim().toLowerCase().replace(/[\s_]+/g, ' ');
}

interface TimezonePickerProps {
    value: string;
    onChange: (tz: string) => void;
    placeholder?: string;
    className?: string;
    id?: string;
}

export const TimezonePicker: React.FC<TimezonePickerProps> = ({
    value,
    onChange,
    placeholder = 'Search timezone...',
    className,
    id,
}) => {
    const [open, setOpen] = useState(false);
    const [search, setSearch] = useState('');

    // Use the original IDs for saved schedules. Recompute offsets on each open,
    // without constructing hundreds of Intl formatters on each keypress.
    const options = useMemo(() => open ? TIMEZONES.map(tz => {
        const label = formatTimezoneLabel(tz);
        return { tz, label, searchText: normalizeSearch(label) };
    }) : [], [open]);
    const query = normalizeSearch(search);
    const filtered = query ? options.filter(option => option.searchText.includes(query)) : options;
    const displayLabel = useMemo(() => {
        const current = value || Intl.DateTimeFormat().resolvedOptions().timeZone;
        return options.find(option => option.tz === current)?.label ?? formatTimezoneLabel(current);
    }, [value, options]);

    const handleSelect = useCallback((tz: string) => {
        onChange(tz);
        setOpen(false);
        setSearch('');
    }, [onChange]);

    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger asChild>
                <Button
                    id={id}
                    variant="outline"
                    role="combobox"
                    aria-expanded={open}
                    className={cn('h-auto min-h-11 min-w-0 w-full justify-between whitespace-normal text-left font-normal', className)}
                >
                    <span className="min-w-0 [overflow-wrap:anywhere]">
                        {displayLabel}
                    </span>
                    <ChevronDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                </Button>
            </PopoverTrigger>
            <PopoverContent
                className="flex max-h-(--radix-popover-content-available-height) w-[var(--radix-popover-trigger-width)] max-w-[calc(100vw-1.5rem)] flex-col p-0"
                align="start"
                collisionPadding={12}
            >
                <div className="flex shrink-0 items-center border-b px-2">
                    <Search className="h-4 w-4 shrink-0 text-muted-foreground" />
                    <Input
                        placeholder={placeholder}
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        aria-label="Search timezones"
                        className="min-h-11 min-w-0 flex-1 border-0 shadow-none focus-visible:ring-0"
                    />
                </div>
                <div className="min-h-0 max-h-[240px] overflow-y-auto py-1">
                    {filtered.length === 0 ? (
                        <div className="py-6 text-center text-sm text-muted-foreground">
                            No timezone found
                        </div>
                    ) : (
                        filtered.map(({ tz, label }) => (
                            <button
                                key={tz}
                                type="button"
                                className={cn(
                                    'block min-h-11 w-full whitespace-normal px-2 py-2 text-left text-sm [overflow-wrap:anywhere] hover:bg-muted',
                                    value === tz && 'bg-muted'
                                )}
                                onClick={() => handleSelect(tz)}
                            >
                                {label}
                            </button>
                        ))
                    )}
                </div>
            </PopoverContent>
        </Popover>
    );
};
