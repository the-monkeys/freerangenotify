import { workflowsAPI } from '../services/api';
import type { Workflow } from '../types';

// The catalog and trigger pickers search locally, so keep fetching the
// server's 100-row pages until every workflow in the reported total is here.
export async function loadWorkflowCatalog(apiKey: string) {
    const workflows: Workflow[] = [];
    const seen = new Set<string>();
    let expected: number | undefined;
    for (;;) {
        const page = await workflowsAPI.list(apiKey, 100, workflows.length);
        const rows = page.workflows ?? [];
        const total = page.total ?? (expected ?? rows.length);
        expected ??= total;
        if (!Number.isSafeInteger(total) || total !== expected || workflows.length + rows.length > total
            || (!rows.length && workflows.length < total)) {
            throw new Error('Could not load the complete workflow list. Refresh and try again.');
        }
        for (const row of rows) {
            if (!row.id || seen.has(row.id)) {
                throw new Error('The workflow list changed while loading. Refresh and try again.');
            }
            seen.add(row.id);
            workflows.push(row);
        }
        if (workflows.length === total) return {workflows, total};
    }
}
