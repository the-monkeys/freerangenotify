import React, { useEffect, useState } from 'react';
import { Popover, PopoverContent, PopoverTrigger } from './ui/popover';
import { Button } from './ui/button';
import SearchInputWithClear from './SearchInput';
import { ChevronsUpDown, Check, X, Loader2 } from 'lucide-react';
import type { User } from '../types';
import { useUserSearch, formatUserLabel } from '../hooks/use-user-search';
import { usersAPI } from '../services/api';

const PAGE_SIZE = 15;

interface UserSearchSelectProps {
    required?: boolean;
    hintId?: string;
    id?: string;
    apiKey: string;
    value: string;
    onChange: (userId: string) => void;
    disabled?: boolean;
    placeholder?: string;
}

const UserSearchSelect: React.FC<UserSearchSelectProps> = ({
    id,
    required,
    hintId,
    apiKey,
    value,
    onChange,
    disabled = false,
    placeholder = 'Select a user',
}) => {
    const [open, setOpen] = useState(false);
    const [search, setSearch] = useState('');
    const [selectedUser, setSelectedUser] = useState<User | null>(null);

    const [page, setPage] = useState(1);
    const { users, totalCount, loading, error } = useUserSearch(apiKey, search, {
        enabled: open && !!apiKey,
        page,
        pageSize: PAGE_SIZE,
    });

    useEffect(() => {
        if (!value) {
            setSelectedUser(null);
            return;
        }
        const fromResults = users.find((u) => u.user_id === value);
        if (fromResults) {
            setSelectedUser(fromResults);
            return;
        }
        if (selectedUser?.user_id === value) return;

        let cancelled = false;
        usersAPI.get(apiKey, value)
            .then((user) => {
                if (!cancelled) setSelectedUser(user);
            })
            .catch(() => {
                if (!cancelled) setSelectedUser(null);
            });
        return () => {
            cancelled = true;
        };
    }, [apiKey, value, users, selectedUser?.user_id]);

    const changeSearch = (text: string) => {
        setSearch(text);
        setPage(1);
    };
    const displayLabel = selectedUser && selectedUser.user_id === value ? formatUserLabel(selectedUser) : null;

    return (
        <Popover open={open} onOpenChange={setOpen}>
            <div className="flex min-w-0 flex-1 items-center gap-1">
                <PopoverTrigger asChild>
                    <Button
                        id={id}
                        variant="outline"
                        role="combobox"
                        aria-required={required || undefined}
                        aria-describedby={hintId}
                        aria-expanded={open}
                        className="min-h-11 min-w-0 flex-1 justify-between font-normal"
                        disabled={disabled}
                        type="button"
                    >
                        <span className={displayLabel ? 'text-foreground truncate' : 'text-muted-foreground truncate'}>
                            {displayLabel || placeholder}
                        </span>
                        <ChevronsUpDown className="h-4 w-4 shrink-0" />
                    </Button>
                </PopoverTrigger>
                {value && !disabled && (
                    <Button type="button" variant="ghost" aria-label="Clear subscriber" className="h-11 w-11 shrink-0"
                        onClick={() => { onChange(''); changeSearch(''); }}>
                        <X className="h-4 w-4" />
                    </Button>
                )}
            </div>
            <PopoverContent className="w-[var(--radix-popover-trigger-width)] min-w-[min(18rem,90vw)] max-h-[var(--radix-popover-content-available-height)] gap-0 overflow-y-auto p-0" align="start" collisionPadding={8}>
                <div className="shrink-0 p-2 border-b border-border">
                    <SearchInputWithClear
                        placeholder="Search by email, name, ID, phone..."
                        value={search}
                        onChange={changeSearch}
                        inputClassName="min-h-11 text-sm"
                        autoFocus
                    />
                </div>
                <div className="min-h-0 max-h-60 overflow-y-auto p-1">
                    {loading && (
                        <div className="flex items-center justify-center py-4">
                            <Loader2 className="h-4 w-4 animate-spin text-muted-foreground" />
                        </div>
                    )}
                    {error && (
                        <p className="text-xs text-destructive text-center py-4">{error}</p>
                    )}
                    {!loading && !error && users.length === 0 && (
                        <p className="text-xs text-muted-foreground text-center py-4">No users found</p>
                    )}
                    {!loading && !error && users.map((user) => {
                        const isSelected = user.user_id === value;
                        return (
                            <button
                                key={user.user_id}
                                type="button"
                                onClick={() => {
                                    setSelectedUser(user);
                                    onChange(user.user_id);
                                    setOpen(false);
                                    changeSearch('');
                                }}
                                className="flex items-center gap-2 w-full min-h-11 text-left px-2 py-1.5 text-sm rounded-sm hover:bg-muted transition-colors"
                            >
                                <Check className={`h-4 w-4 shrink-0 ${isSelected ? 'opacity-100' : 'opacity-0'}`} />
                                <div className="flex-1 min-w-0">
                                    <div className="truncate font-medium">{user.email || user.full_name || user.user_id}</div>
                                    <div className="text-xs text-muted-foreground truncate">{user.full_name || user.external_id || user.user_id}</div>
                                </div>
                            </button>
                        );
                    })}
                </div>
                {!loading && !error && totalCount > PAGE_SIZE && (
                    <div className="flex shrink-0 items-center justify-between gap-2 border-t p-1">
                        <Button type="button" variant="outline" className="min-h-11" aria-label="Previous subscribers"
                            disabled={page === 1} onClick={() => setPage(page - 1)}>Previous</Button>
                        <span role="status" className="text-xs">{page} of {Math.ceil(totalCount / PAGE_SIZE)}</span>
                        <Button type="button" variant="outline" className="min-h-11" aria-label="Next subscribers"
                            disabled={page * PAGE_SIZE >= totalCount} onClick={() => setPage(page + 1)}>Next</Button>
                    </div>
                )}
            </PopoverContent>
        </Popover>
    );
};

export default UserSearchSelect;
