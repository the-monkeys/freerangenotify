// Component entry for legacy WhatsApp tests only. The dashboard keeps the
// Upcoming page and never imports this entry or the retired provider.
import { useCallback, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Toaster } from 'sonner';
import { Connection } from '../../ui/src/components/whatsapp/ChannelConnections';
import WhatsAppConnect from '../../ui/src/components/whatsapp/WhatsAppConnect';
import WhatsAppTemplates from '../../ui/src/pages/whatsapp/WhatsAppTemplates';
import WhatsAppRichTemplates from '../../ui/src/pages/whatsapp/WhatsAppRichTemplates';
import WhatsAppConversations from '../../ui/src/pages/whatsapp/WhatsAppConversations';
import type { ChannelConnectionView } from '../../ui/src/services/api';

function CompatibilityPanel() {
  const [revision, setRevision] = useState(0);
  const [binding, setBinding] = useState('');
  const loaded = useCallback((view: ChannelConnectionView) => {
    setBinding([view.id, view.effective_revision ?? view.revision, view.provider, view.account_id, view.sender_id].join(':'));
  }, []);
  const refresh = async () => {
    setBinding('');
    setRevision(value => value + 1);
  };
  const props = {appId: 'channel', apiKey: 'dashboard:channel'};
  return <>
    <Toaster />
    <Connection key={revision} appId={props.appId} channel="whatsapp" environmentId="default" onLoaded={loaded} onChanged={refresh} />
    <WhatsAppConnect appId={props.appId} onChanged={refresh} />
    {binding && <section key={binding}>
      <WhatsAppTemplates {...props} bindingKey={binding} />
      <WhatsAppRichTemplates {...props} bindingKey={binding} />
      <WhatsAppConversations {...props} />
    </section>}
  </>;
}

createRoot(document.getElementById('root')!).render(<CompatibilityPanel />);
