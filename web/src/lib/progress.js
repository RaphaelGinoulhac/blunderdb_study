/** `answers` maps a question id to its latest answer, whose `correct` is null when unknown. */
export function progressText(ids, answers) {
    const answered = ids.filter((id) => answers.has(id));
    const scored = answered.filter((id) => answers.get(id).correct !== null);
    const correct = scored.filter((id) => answers.get(id).correct);

    const doneText = `${percent(answered.length, ids.length)} done`;
    if (scored.length === 0) return doneText;
    return `${doneText} · ${percent(correct.length, scored.length)} correct`;
}

/** 0% and 100% are only shown when exact: 1 of 953 reads 1%, and 952 of 953 reads 99%. */
function percent(part, total) {
    if (part === 0) return '0%';
    if (part === total) return '100%';
    return `${Math.min(99, Math.max(1, Math.round((100 * part) / total)))}%`;
}
