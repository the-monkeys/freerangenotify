import type { CreateApplicationRequest } from '../types';

export interface PendingApplicationCreation {
  key: string;
  payload: Pick<CreateApplicationRequest, 'app_name' | 'description' | 'tenant_id'>;
}

const draftKey = (ownerID: string) => `frn:application-creation:${ownerID}`;

// Keep only this form's identification fields, never credentials or API keys.
export function readApplicationCreation(ownerID: string): PendingApplicationCreation | null {
  if (!ownerID) return null;
  try {
    const raw = sessionStorage.getItem(draftKey(ownerID));
    if (!raw) return null;
    const draft = JSON.parse(raw);
    if (typeof draft?.key !== 'string' || !/^[a-f0-9-]{36}$/.test(draft.key) ||
      typeof draft?.payload?.app_name !== 'string' ||
      (draft.payload.description !== undefined && typeof draft.payload.description !== 'string') ||
      (draft.payload.tenant_id !== undefined && typeof draft.payload.tenant_id !== 'string')) return null;
    return { key: draft.key, payload: {
      app_name: draft.payload.app_name,
      description: draft.payload.description,
      tenant_id: draft.payload.tenant_id,
    } };
  } catch { return null; }
}

export function saveApplicationCreation(ownerID: string, draft: PendingApplicationCreation): void {
  if (!ownerID) throw new Error('Sign in before creating an application.');
  try { sessionStorage.setItem(draftKey(ownerID), JSON.stringify(draft)); }
  catch { throw new Error('This browser could not keep your application draft safe for retries. Allow browser storage and try again.'); }
}

export function clearApplicationCreation(ownerID: string, operationKey: string): void {
  try {
    // A response from an unmounted form must not erase a newer operation.
    if (readApplicationCreation(ownerID)?.key === operationKey) sessionStorage.removeItem(draftKey(ownerID));
  }
  catch { /* A retained receipt can only replay the same completed creation. */ }
}
