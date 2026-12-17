import React, { useEffect, useRef } from 'react';

interface SlidePanelProps {
    open: boolean;
    onClose: () => void;
    title?: string;
    size?: 'default' | 'full';
    children: React.ReactNode;
}

/**
 * A right-to-left slide panel overlay.
 * - Desktop: 55% width
 * - Tablet: 75% width
 * - Mobile: full width
 * Includes backdrop, close button, and Escape key support.
 */
const SlidePanel: React.FC<SlidePanelProps> = ({ open, onClose, title, size = 'default', children }) => {
    const panelRef = useRef<HTMLDivElement>(null);
    const closeRef = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        const panel = panelRef.current;
        if (!open || !panel) return;

        // The focused item is unmounted when its dropdown dismisses. Remember
        // the persistent trigger while the menu still identifies it.
        const active = document.activeElement;
        const triggerId = active?.closest('[role="menu"]')?.getAttribute('aria-labelledby');
        const trigger = triggerId ? document.getElementById(triggerId) : null;
        const opener = trigger?.getAttribute('aria-haspopup') === 'menu' ? trigger : active;
        const overflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        if (!panel.contains(opener)) closeRef.current?.focus({ preventScroll: true });

        return () => {
            document.body.style.overflow = overflow;
            if (opener instanceof HTMLElement && opener.isConnected && !panel.contains(opener)) {
                opener.focus({ preventScroll: true });
            }
        };
    }, [open]);

    useEffect(() => {
        const panel = panelRef.current;
        if (!open || !panel) return;

        const handleKey = (event: KeyboardEvent) => {
            // Portaled menus and nested dialogs manage their own keyboard navigation.
            if (event.defaultPrevented || event.isComposing) return;
            const active = document.activeElement;
            if (active !== document.body && !panel.contains(active)) return;
            if (event.key === 'Escape') {
                event.preventDefault();
                onClose();
                return;
            }
            if (event.key !== 'Tab' || event.altKey || event.ctrlKey || event.metaKey) return;
            const controls = Array.from(panel.querySelectorAll<HTMLElement>(
                'a[href], button, input, select, textarea, summary, iframe, [tabindex], [contenteditable="true"]'
            )).filter(element => {
                if (element.tabIndex < 0 || element.matches(':disabled') || element.closest('[hidden], [inert]')) return false;
                for (let node: HTMLElement | null = element; node && node !== panel; node = node.parentElement) {
                    const style = getComputedStyle(node);
                    if (style.display === 'none' || style.visibility === 'hidden') return false;
                }
                return true;
            });
            const first = controls[0];
            const last = controls[controls.length - 1];
            if (active === document.body || active === (event.shiftKey ? first : last)) {
                event.preventDefault();
                (event.shiftKey ? last : first)?.focus();
            }
        };
        document.addEventListener('keydown', handleKey);
        return () => document.removeEventListener('keydown', handleKey);
    }, [open, onClose]);

    return (
        <>
            {/* Backdrop */}
            <div
                aria-hidden="true"
                className={`fixed inset-0 z-40 bg-black/40 transition-opacity duration-300 motion-reduce:transition-none ${open ? 'opacity-100' : 'opacity-0 pointer-events-none'}`}
                onClick={onClose}
            />

            {/* Panel */}
            <div
                ref={panelRef}
                role="dialog"
                aria-label={title || 'Preview'}
                aria-modal={open || undefined}
                aria-hidden={!open}
                inert={!open}
                className={`
                    fixed top-0 right-0 z-50 h-full bg-background shadow-2xl
                    flex flex-col
                    ${size === 'full' ? 'w-full' : 'w-full sm:w-3/4 lg:w-[55%]'}
                    transition-transform duration-300 motion-reduce:transition-none ease-in-out
                    ${open ? 'translate-x-0' : 'translate-x-full'}
                `}
            >
                {/* Header */}
                <div className="flex items-center justify-between px-5 py-4 border-b border-border shrink-0">
                    <h3 title={title} className="min-w-0 line-clamp-3 text-base font-semibold text-foreground [overflow-wrap:anywhere]">
                        {title || 'Preview'}
                    </h3>
                    <button
                        ref={closeRef}
                        type="button"
                        onClick={onClose}
                        className="min-h-11 min-w-11 inline-flex items-center justify-center p-1.5 rounded-md text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
                        aria-label="Close panel"
                    >
                        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none"
                            stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                            <line x1="18" y1="6" x2="6" y2="18" />
                            <line x1="6" y1="6" x2="18" y2="18" />
                        </svg>
                    </button>
                </div>

                {/* Body — scrollable */}
                <div className="flex-1 overflow-y-auto p-5">
                    {children}
                </div>
            </div>
        </>
    );
};

export { SlidePanel };
