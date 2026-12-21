import React from 'react';
import { Search, X } from 'lucide-react';
import { Input } from './ui/input';
import { cn } from '../lib/utils';

interface SearchInputProps {
    value: string;
    onChange: (value: string) => void;
    placeholder?: string;
    ariaLabel?: string;
    className?: string;
    inputClassName?: string;
    showSearchIcon?: boolean;
    autoFocus?: boolean;
    type?: string;
}

export const SearchInput: React.FC<SearchInputProps> = ({
    value,
    onChange,
    placeholder = 'Search...',
    className,
    ariaLabel,
    inputClassName,
    showSearchIcon = false,
    autoFocus = false,
    type = 'text',
}) => {
    const inputRef = React.useRef<HTMLInputElement>(null);

    return (
        <div className={cn('relative', className)}>
            {showSearchIcon && (
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground pointer-events-none" />
            )}
            <Input
                ref={inputRef}
                type={type}
                aria-label={ariaLabel}
                placeholder={placeholder}
                value={value}
                onChange={(e) => onChange(e.target.value)}
                autoFocus={autoFocus}
                className={cn(
                    'min-h-11 pr-11',
                    type === 'search' && '[&::-webkit-search-cancel-button]:hidden',
                    showSearchIcon && 'pl-9',
                    inputClassName
                )}
            />
            {value.length > 0 && (
                <button
                    type="button"
                    aria-label="Clear search"
                    onClick={() => {
                        inputRef.current?.focus();
                        onChange('');
                    }}
                    className="absolute right-0 top-1/2 grid size-11 -translate-y-1/2 place-items-center rounded-lg text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                    <X className="h-4 w-4" />
                </button>
            )}
        </div>
    );
};

export default SearchInput;
