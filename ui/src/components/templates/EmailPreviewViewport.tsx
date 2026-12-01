import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { Monitor, Smartphone, Tablet } from 'lucide-react';
import { Button } from '../ui/button';
import { EMAIL_PREVIEW_DEVICES, emailPreviewLayout, type EmailPreviewDevice } from '../../lib/emailPreview';
import { buildEmailPreviewDocument, readPreviewVariableEdit } from '../../lib/templatePreviewSecurity';

const icons = { desktop: Monitor, tablet: Tablet, mobile: Smartphone };

export function EmailPreviewViewport({ html, sandbox = 'allow-scripts', title = 'Editable Rendered Preview', variables = [], onVariableEdit }: { html: string; sandbox?: '' | 'allow-scripts'; title?: string; variables?: readonly string[]; onVariableEdit?: (variable: string, value: string) => void }) {
  const [device, setDevice] = useState<EmailPreviewDevice>('desktop');
  const [availableWidth, setAvailableWidth] = useState(1);
  const workspace = useRef<HTMLDivElement>(null);
  const frame = useRef<HTMLIFrameElement>(null);
  const documentHTML = useMemo(() => buildEmailPreviewDocument(html, !!onVariableEdit && sandbox === 'allow-scripts'), [html, onVariableEdit, sandbox]);
  useEffect(() => {
    if (!onVariableEdit) return;
    const receive = (event: MessageEvent) => {
      const edit = readPreviewVariableEdit(event, frame.current?.contentWindow ?? null, variables);
      if (edit) onVariableEdit(edit.variable, edit.value);
    };
    window.addEventListener('message', receive);
    return () => window.removeEventListener('message', receive);
  }, [onVariableEdit, variables]);
  useLayoutEffect(() => {
    const element = workspace.current;
    if (!element) return;
    const measure = () => setAvailableWidth(Math.max(1, element.clientWidth - 24));
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  const layout = emailPreviewLayout(device, availableWidth);
  return <div className="flex h-full min-h-0 min-w-0 flex-col">
    <div role="group" aria-label="Email preview size" className="flex shrink-0 flex-wrap items-center gap-2 border-b border-border px-3 py-2">
      {(Object.keys(EMAIL_PREVIEW_DEVICES) as EmailPreviewDevice[]).map(value => {
        const Icon = icons[value];
        return <Button key={value} size="icon" variant={device === value ? 'default' : 'outline'}
          aria-label={EMAIL_PREVIEW_DEVICES[value].label} title={`${EMAIL_PREVIEW_DEVICES[value].label} preview (${EMAIL_PREVIEW_DEVICES[value].width}px)`}
          aria-pressed={device === value} onClick={() => setDevice(value)} className="size-11 sm:size-8">
          <Icon className="size-4" aria-hidden="true" />
        </Button>;
      })}
      <span aria-live="polite" className="ml-auto text-xs text-muted-foreground">{layout.width}px</span>
    </div>
    <div ref={workspace} className="min-h-0 min-w-0 flex-1 overflow-auto bg-muted/20 p-3 [scrollbar-gutter:stable]">
      <div data-testid="email-preview-surface" className="relative mx-auto bg-white shadow-sm ring-1 ring-border"
        style={{ width: layout.scaledWidth, height: layout.scaledHeight }}>
        <iframe ref={frame} srcDoc={documentHTML} sandbox={sandbox} title={title}
          width={layout.width} height={layout.height} className="absolute left-0 top-0 border-0 bg-white"
          style={{ width: layout.width, height: layout.height, transform: `scale(${layout.scale})`, transformOrigin: 'top left' }} />
      </div>
    </div>
  </div>;
}
