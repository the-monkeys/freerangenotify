import DOMPurify from 'dompurify';

// Sanitize display copies only. Persisted HTML, variables and API payloads are unchanged.
export function sanitizeInlinePreview(html: string): string {
  return DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true },
    ADD_ATTR: ['contenteditable'],
    FORBID_TAGS: ['style', 'form', 'input', 'button', 'textarea', 'select'],
  });
}

const editingStyle = `<style>
.frn-editable { outline:none; cursor:text; border-radius:2px; min-width:1ch; display:inline; }
.frn-editable:hover { outline:2px dashed #3b82f6; background-color:rgba(59,130,246,.05); }
.frn-editable:focus { outline:2px solid #3b82f6; background-color:rgba(59,130,246,.08); }
</style>`;

// This is the only script added to an editable email preview, after sanitization.
const editingBridge = `<script>
document.addEventListener('DOMContentLoaded', function() {
  document.querySelectorAll('[data-frn-var]').forEach(function(el) {
    el.addEventListener('input', function() {
      window.parent.postMessage({type:'frn-var-edit', variable:el.getAttribute('data-frn-var'), value:el.textContent || ''}, '*');
    });
  });
});
</script>`;

export function buildEmailPreviewDocument(html: string, editable: boolean): string {
  const clean = DOMPurify.sanitize(html, {
    WHOLE_DOCUMENT: true,
    ADD_ATTR: ['contenteditable'],
    FORBID_TAGS: ['iframe', 'object', 'embed', 'base', 'form', 'input', 'button', 'textarea', 'select'],
  });
  if (!editable) return clean;
  return clean.replace('</head>', editingStyle + '</head>').replace('</body>', editingBridge + '</body>');
}

export function readPreviewVariableEdit(event: Pick<MessageEvent, 'source' | 'data'>, source: Window | null, variables: readonly string[]): { variable: string; value: string } | null {
  if (!source || event.source !== source || event.data?.type !== 'frn-var-edit'
    || typeof event.data.variable !== 'string' || !variables.includes(event.data.variable)
    || typeof event.data.value !== 'string') return null;
  return { variable: event.data.variable, value: event.data.value };
}
