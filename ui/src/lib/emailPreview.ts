export const EMAIL_PREVIEW_DEVICES = {
  desktop: { label: 'Desktop', width: 1024, height: 768 },
  tablet: { label: 'Tablet', width: 768, height: 1024 },
  mobile: { label: 'Mobile', width: 390, height: 844 },
} as const;
export type EmailPreviewDevice = keyof typeof EMAIL_PREVIEW_DEVICES;
export function emailPreviewLayout(device: EmailPreviewDevice, availableWidth: number) {
  const viewport = EMAIL_PREVIEW_DEVICES[device];
  const available = Number.isFinite(availableWidth) ? Math.max(1, availableWidth) : 1;
  const scale = Math.min(1, available / viewport.width);
  return { ...viewport, scale, scaledWidth: viewport.width * scale, scaledHeight: viewport.height * scale };
}
