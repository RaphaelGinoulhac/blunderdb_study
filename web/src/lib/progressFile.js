// The exported progress: { version, exportedAt, flagged: [id], answers: { id: { correct, date } } }.
const VERSION = 1;

export function progressToText(flagged, answers, exportedAt) {
    return JSON.stringify({ version: VERSION, exportedAt, flagged: [...flagged], answers: Object.fromEntries(answers) }, null, 2);
}

/** Throws when the text is not a progress file, so that an import never replaces progress with garbage. */
export function progressFromText(text) {
    const progress = JSON.parse(text);
    if (progress?.version !== VERSION) throw new Error('not a progress file of this version');
    if (!Array.isArray(progress.flagged) || !progress.flagged.every((id) => typeof id === 'string')) throw new Error('unreadable flags');
    if (!isObject(progress.answers) || !Object.values(progress.answers).every(isAnswer)) throw new Error('unreadable answers');
    return progress;
}

function isAnswer(value) {
    return isObject(value) && [true, false, null].includes(value.correct) && (value.date === null || typeof value.date === 'string');
}

function isObject(value) {
    return value !== null && typeof value === 'object' && !Array.isArray(value);
}
