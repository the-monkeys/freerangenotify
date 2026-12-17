// Keep bare keywords aligned with templateKeywordsSet in template_service.go.
// A dotted field is always explicit, even when its name is a keyword.
const bareActions = new Set([
    'if', 'else', 'end', 'range', 'with', 'define', 'template', 'block',
    'nil', 'not', 'and', 'or', 'eq', 'ne', 'lt', 'le', 'gt', 'ge',
    'print', 'printf', 'println', 'len', 'index', 'call', 'html', 'js', 'urlquery',
]);

export function mergeTemplateVariables(declared: readonly string[] = [], ...parts: string[]): string[] {
    const names = new Set(declared);
    for (const text of parts) {
        for (const [, dot, name] of text.matchAll(/{{\s*(\.?)(\w+)\s*}}/g)) {
            if (dot || !bareActions.has(name)) names.add(name);
        }
    }
    return [...names];
}
