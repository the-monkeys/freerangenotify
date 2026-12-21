import { SelectItem } from '../ui/select';

const existingChannels: Record<string, string> = {
    discord: 'Discord', slack: 'Slack', teams: 'Microsoft Teams', push: 'Push',
};

export function DeliveryChannelOptions({ legacyChannels = [] }: { legacyChannels?: string[] }) {
    return <>
        <SelectItem value="email">Email</SelectItem>
        <SelectItem value="sms">SMS</SelectItem>
        <SelectItem value="whatsapp" disabled>WhatsApp (Upcoming)</SelectItem>
        <SelectItem value="webhook">Webhook</SelectItem>
        <SelectItem value="in_app">In-App</SelectItem>
        <SelectItem value="sse">SSE (Server-Sent Events)</SelectItem>
        {Object.entries(existingChannels).filter(([channel]) => legacyChannels.includes(channel)).map(([channel, label]) =>
            <SelectItem key={channel} value={channel}>{label} (existing templates)</SelectItem>)}
    </>;
}
