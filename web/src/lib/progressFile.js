// The exported progress: { version, exportedAt, flagged: [id], answers: { id: { correct, date, failed } }, notes: { id: { text, date } }, activeDays: ['YYYY-MM-DD'] }.
const VERSION = 1;

export function progressToText({ flagged, answers, notes, activeDays }, exportedAt) {
    const progress = {
        version: VERSION,
        exportedAt,
        flagged: [...flagged],
        answers: Object.fromEntries(answers),
        notes: Object.fromEntries(notes),
        activeDays: [...activeDays]
    };
    return JSON.stringify(progress, null, 2);
}

/** Throws when the text is not a progress file, so that an import never replaces progress with garbage. */
export function progressFromText(text) {
    const progress = JSON.parse(text);
    if (progress?.version !== VERSION) throw new Error('not a progress file of this version');
    if (!Array.isArray(progress.flagged) || !progress.flagged.every((id) => typeof id === 'string')) throw new Error('unreadable flags');
    if (!isObject(progress.answers) || !Object.values(progress.answers).every(isAnswer)) throw new Error('unreadable answers');
    if (!isObject(progress.notes) || !Object.values(progress.notes).every(isNote)) throw new Error('unreadable notes');
    if (progress.activeDays !== undefined && !isDayList(progress.activeDays)) throw new Error('unreadable active days');
    return progress;
}

/** Files exported before `failed` existed do not have it. */
function isAnswer(value) {
    return (
        isObject(value) &&
        [true, false, null].includes(value.correct) &&
        (value.date === null || typeof value.date === 'string') &&
        [true, false, undefined].includes(value.failed)
    );
}

function isNote(value) {
    return isObject(value) && typeof value.text === 'string' && typeof value.date === 'string';
}

function isDayList(value) {
    return Array.isArray(value) && value.every((day) => typeof day === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(day));
}

function isObject(value) {
    return value !== null && typeof value === 'object' && !Array.isArray(value);
}
