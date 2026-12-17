/**
 * PhoneInput — Country-code-aware phone number input.
 *
 * Features:
 * - Auto-detects user's country from browser timezone on mount.
 * - Searchable country dropdown with flag emojis and dial codes.
 * - Emits full E.164-compatible phone strings (dialCode + localNumber).
 * - Leaves optional phone numbers empty until a local number is entered.
 *
 * @example
 *   <PhoneInput
 *     id="user-phone"
 *     value={phone}
 *     onChange={setPhone}
 *     placeholder="9876543210"
 *   />
 */

import { useState, useMemo, useCallback } from "react";
import { Check, ChevronsUpDown } from "lucide-react";
import { cn } from "../lib/utils";
import { Button } from "./ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "./ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "./ui/popover";
import { Input } from "./ui/input";
import { COUNTRIES, getFlagEmoji } from "../lib/countries";
import {
  detectDefaultCountry,
  findCountryByCode,
  parsePhoneValue,
} from "../lib/phoneUtils";

// ─── Types ────────────────────────────────────────────────────────────────────

export interface PhoneInputProps {
  /** HTML id for the number input element. */
  id?: string;
  /** Full phone string, e.g. "+919876543210". */
  value?: string;
  /** Called with full E.164 string on every change. */
  onChange?: (value: string) => void;
  /** Placeholder for the local number input. */
  placeholder?: string;
  /** Disables both the dropdown and the text input. */
  disabled?: boolean;
}

// ─── Component ────────────────────────────────────────────────────────────────

export function PhoneInput({
  id,
  value = "",
  onChange,
  placeholder = "Phone number",
  disabled,
}: PhoneInputProps) {
  const [open, setOpen] = useState(false);

  // Compute initial state from value (if present) or timezone detection.
  const initialState = useMemo(() => {
    if (value) {
      const parsed = parsePhoneValue(value);
      if (parsed.countryCode) {
        return { country: parsed.countryCode, local: parsed.localNumber };
      }
      return { country: detectDefaultCountry(), local: value };
    }
    return { country: detectDefaultCountry(), local: "" };
  }, []); // eslint-disable-line react-hooks/exhaustive-deps — intentionally run once

  const [selectedCountry, setSelectedCountry] = useState(initialState.country);
  const [localNumber, setLocalNumber] = useState(initialState.local);

  // Derive the current country object (with fallback).
  const country = useMemo(
    () => findCountryByCode(selectedCountry) ?? COUNTRIES[0],
    [selectedCountry],
  );

  const handleCountryChange = useCallback(
    (code: string) => {
      setSelectedCountry(code);
      setOpen(false);
      const newCountry = findCountryByCode(code);
      if (onChange && newCountry) {
        onChange(/\d/.test(localNumber) ? newCountry.dialCode + localNumber : "");
      }
    },
    [localNumber, onChange],
  );

  const handleNumberChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const cleaned = e.target.value.replace(/[^\d\s\-()]/g, "");
      setLocalNumber(cleaned);
      if (onChange) {
        onChange(/\d/.test(cleaned) ? country.dialCode + cleaned : "");
      }
    },
    [country.dialCode, onChange],
  );

  return (
    <div className="flex min-w-0 flex-wrap gap-2">
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            variant="outline"
            role="combobox"
            aria-expanded={open}
            aria-label={`Country code: ${country.name} ${country.dialCode}`}
            className="min-h-11 grow basis-[140px] justify-between px-3"
            disabled={disabled}
            data-testid="phone-country-trigger"
          >
            <span className="truncate">
              {getFlagEmoji(country.code)} {country.dialCode}
            </span>
            <ChevronsUpDown className="ml-1 h-4 w-4 shrink-0 opacity-50" />
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-[300px] max-w-[calc(100vw-2rem)] p-0" align="start" collisionPadding={12}>
          <Command className="max-h-[calc(var(--radix-popover-content-available-height)-2px)] [&_[data-slot=command-input-wrapper]]:h-11 [&_[data-slot=command-input-wrapper]]:shrink-0">
            <CommandInput placeholder="Search country..." />
            <CommandList className="min-h-0">
              <CommandEmpty>No country found.</CommandEmpty>
              <CommandGroup>
                {COUNTRIES.map((c) => (
                  <CommandItem
                    className="min-h-11"
                    key={c.code}
                    value={`${c.name} ${c.dialCode} ${c.code}`}
                    onSelect={() => handleCountryChange(c.code)}
                    data-testid={`phone-country-${c.code}`}
                  >
                    <Check
                      className={cn(
                        "mr-2 h-4 w-4",
                        selectedCountry === c.code
                          ? "opacity-100"
                          : "opacity-0",
                      )}
                    />
                    <span className="mr-2">{getFlagEmoji(c.code)}</span>
                    <span className="min-w-0 flex-1 whitespace-normal [overflow-wrap:anywhere]">{c.name}</span>
                    <span className="text-muted-foreground">
                      {c.dialCode}
                    </span>
                  </CommandItem>
                ))}
              </CommandGroup>
            </CommandList>
          </Command>
        </PopoverContent>
      </Popover>
      <Input
        id={id}
        type="tel"
        placeholder={placeholder}
        value={localNumber}
        onChange={handleNumberChange}
        className="min-h-11 min-w-0 flex-[2_1_10rem]"
        disabled={disabled}
        data-testid="phone-number-input"
      />
    </div>
  );
}
