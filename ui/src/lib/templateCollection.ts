export interface TemplateCollectionFilters { search?: string; channel?: string }

export function replaceTemplateSnapshot<T extends { id: string }>(templates: T[], previousID: string, snapshot: T): T[] {
  return templates.map(template => template.id === previousID ? { ...template, ...snapshot } : template);
}

export function templateMatchesCollection(template: { name: string; channel: string }, filters: TemplateCollectionFilters): boolean {
  return (!filters.channel || template.channel === filters.channel)
    && (!filters.search?.trim() || template.name.toLowerCase().includes(filters.search.trim().toLowerCase()));
}

export function templateListPath(limit: number, offset: number, filters: TemplateCollectionFilters = {}): string {
  const params = new URLSearchParams({ limit: String(limit), offset: String(offset) });
  if (filters.search?.trim()) params.set('search', filters.search.trim());
  if (filters.channel) params.set('channel', filters.channel);
  return `/templates/?${params}`;
}
