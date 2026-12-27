/**
 * Counts the latest answers to `ids`. `answers` maps a question id to its latest answer, whose
 * `correct` is null when unknown.
 */
export function countProgress(ids, answers) {
    const results = ids.filter((id) => answers.has(id)).map((id) => answers.get(id).correct);
    return {
        done: results.length,
        correct: results.filter((r) => r === true).length,
        incorrect: results.filter((r) => r === false).length,
        unknown: results.filter((r) => r === null).length
    };
}

/** Whether a position was ever answered wrong. `failed` remembers it once a later answer is correct. */
export function hasFailed(answer) {
    return answer?.correct === false || answer?.failed === true;
}

/** 0% and 100% are only shown when exact: 1 of 953 reads 1%, and 952 of 953 reads 99%. */
export function percent(part, total) {
    if (part === 0) return '0%';
    if (part === total) return '100%';
    return `${Math.min(99, Math.max(1, Math.round((100 * part) / total)))}%`;
}
