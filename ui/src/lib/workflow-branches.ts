import type { StepCondition, WorkflowStep } from '../types';

type DraftStep = Omit<WorkflowStep, 'id'> & { id?: string };
export type BranchTargets = Partial<Record<'on_success' | 'on_failure' | 'readFrom', number>>;

// The editor selects steps by order. Only a referenced unsaved step needs
// a client ID. The server still assigns IDs to other new steps.
export function applyBranchTargets(
    steps: DraftStep[], index: number, changes: BranchTargets,
    makeId = () => crypto.randomUUID(),
): DraftStep[] {
    const result = [...steps];
    const condition = { ...steps[index] };
    for (const key of ['on_success', 'on_failure'] as const) {
        const order = changes[key];
        if (order === undefined) continue;
        if (order === 0) {
            delete condition[key];
            continue;
        }
        const target = result.findIndex((step, i) => i > index && step.order === order);
        if (target < 0) throw new Error('Select a later step or end the workflow.');
        const id = result[target].id || makeId();
        result[target] = { ...result[target], id };
        condition[key] = id;
    }
    if (changes.readFrom !== undefined) {
        const source = steps.findIndex((step, i) =>
            i < index && step.type === 'channel' && step.order === changes.readFrom);
        const rule = condition.config.condition;
        if (source < 0 || rule?.operator !== 'not_read') throw new Error('Choose an earlier notification.');
        const id = steps[source].id || makeId();
        result[source] = { ...steps[source], id };
        condition.config = { ...condition.config, condition: { ...rule, field: id } };
    }
    result[index] = condition;
    return result;
}

function referencedStep(condition?: StepCondition) {
    if (condition?.operator === 'not_read') return condition.field;
    return condition?.field?.startsWith('steps.') ? condition.field.split('.')[1] : undefined;
}

export function referencesReceipt(step: DraftStep, id: string) {
    return [step.skip_if, step.config.condition].some(rule => rule?.operator === 'not_read' && rule.field === id);
}

export function referencesStep(step: DraftStep, id: string) {
    return [step.on_success, step.on_failure, referencedStep(step.skip_if),
        referencedStep(step.config.condition)].includes(id);
}

// Duplicating a graph must remap references along with its step IDs.
export function duplicateWorkflowSteps(steps: WorkflowStep[], makeId = () => crypto.randomUUID()) {
    const ids = new Map(steps.filter(step => step.id).map(step => [step.id, makeId()]));
    function rewrite(condition: StepCondition) {
        const old = referencedStep(condition);
        const next = old && ids.get(old);
        if (!next) return condition;
        return { ...condition, field: condition.operator === 'not_read' ? next
            : condition.field.replace('steps.' + old, 'steps.' + next) };
    }
    return steps.map(step => {
        const copy = { ...step, id: ids.get(step.id), config: { ...step.config } };
        if (step.on_success) copy.on_success = ids.get(step.on_success) ?? step.on_success;
        if (step.on_failure) copy.on_failure = ids.get(step.on_failure) ?? step.on_failure;
        if (step.skip_if) copy.skip_if = rewrite(step.skip_if);
        if (step.config.condition) copy.config.condition = rewrite(step.config.condition);
        return copy;
    });
}
