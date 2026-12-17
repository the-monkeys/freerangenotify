import type { Notification, Template } from '../../types';

type TemplateSummary = Pick<Template, 'id' | 'name'>;

// A word-break opportunity preserves the copied identifier and its accessible text.
export function wrapIdentifier(value: string) {
    const parts = value.split(/(?<=[_@.+-])/);
    return parts.length === 1 ? value : parts.map((part, index) => (
        <span key={index}>{index > 0 && <wbr />}{part}</span>
    ));
}

// Body text can contain sensitive details. Keep it inside the opened receipt.
export function notificationLabel(item: Notification, templates: TemplateSummary[]) {
    if (item.content?.title?.trim()) return item.content.title;
    const name = item.template_id && templates.find(t => t.id === item.template_id)?.name;
    return name ? `Template ${name}` : 'No title';
}

export function NotificationHistoryTitle({ item, templates, onOpen }: {
    item: Notification;
    templates: TemplateSummary[];
    onOpen: (item: Notification) => void;
}) {
    const label = notificationLabel(item, templates);
    return (
        <button type="button"
            className="min-h-11 min-w-11 max-w-full lg:max-w-48 whitespace-normal [overflow-wrap:anywhere] text-left underline-offset-4 hover:underline focus-visible:outline-2"
            aria-label={`Open notification ${label} (${item.notification_id})`}
            onClick={event => {
                event.stopPropagation();
                onOpen(item);
            }}
        >
            <span className="line-clamp-3 text-balance sm:line-clamp-none">{wrapIdentifier(label)}</span>
        </button>
    );
}
