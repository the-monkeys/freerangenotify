import React, { useState, useCallback, useId } from 'react';
import { Textarea } from './ui/textarea';

interface JsonEditorProps {
    label?: string;
    value: string;
    onChange: (value: string) => void;
    hint?: string;
    placeholder?: string;
    rows?: number;
    required?: boolean;
    disabled?: boolean;
    /** When supplied, the parent validates both syntax and the expected data shape. */
    validationError?: string | null;
}

const JsonEditor: React.FC<JsonEditorProps> = ({
    label,
    value,
    onChange,
    hint,
    placeholder = '{\n  "key": "value"\n}',
    rows = 6,
    required = false,
    disabled = false,
    validationError,
}) => {
    const fieldId = useId();
    const [syntaxError, setError] = useState<string | null>(null);
    const error = validationError === undefined ? syntaxError : validationError;

    const handleBlur = useCallback(() => {
        if (validationError) return;
        if (!value.trim()) {
            setError(null);
            return;
        }
        try {
            const parsed = JSON.parse(value);
            const formatted = JSON.stringify(parsed, null, 2);
            onChange(formatted);
            setError(null);
        } catch (e: any) {
            setError(`Invalid JSON: ${e.message}`);
        }
    }, [value, onChange, validationError]);

    return (
        <div className="space-y-1.5">
            {label && (
                <label htmlFor={fieldId} className="text-sm font-medium text-foreground">
                    {label}
                    {required && <span className="text-destructive ml-0.5">*</span>}
                </label>
            )}
            <Textarea
                id={fieldId}
                aria-required={required || undefined}
                aria-invalid={error ? true : undefined}
                aria-describedby={error || hint ? `${fieldId}-description` : undefined}
                value={value}
                onChange={(e) => onChange(e.target.value)}
                onBlur={handleBlur}
                placeholder={placeholder}
                rows={rows}
                disabled={disabled}
                className={`field-sizing-fixed font-mono text-sm ${error ? 'border-destructive ring-destructive/20' : ''}`}
            />
            {error && <p id={`${fieldId}-description`} className="text-xs text-destructive">{error}</p>}
            {!error && hint && <p id={`${fieldId}-description`} className="text-xs text-muted-foreground">{hint}</p>}
        </div>
    );
};

export default JsonEditor;
