export const FILTERS = [
    { kind: 'all', label: 'All' },
    { kind: 'double', label: 'Double' },
    { kind: 'take', label: 'Take' },
    { kind: 'checker', label: 'Checker' }
];

export function filterByKind(questionIds, questions, kind) {
    if (kind === 'all') return questionIds;
    return questionIds.filter((id) => questions[id].kind === kind);
}
