import type { ApplicationSummary } from './api';

type ApplicationPage = { applications: ApplicationSummary[]; total_count: number; page_size: number };

export async function loadBillingApplications(fetchPage: (page: number) => Promise<ApplicationPage>): Promise<ApplicationSummary[]> {
  const applications: ApplicationSummary[] = [];
  for (let page = 1; ; page++) {
    const result = await fetchPage(page);
    applications.push(...result.applications);
    if (page * result.page_size >= result.total_count) return applications;
    if (result.applications.length === 0 || result.page_size <= 0) {
      throw new Error('Application list changed while loading. Please retry.');
    }
  }
}
