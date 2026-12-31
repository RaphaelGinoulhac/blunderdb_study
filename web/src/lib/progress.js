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

/** The phone's local date as YYYY-MM-DD. Not toISOString(): that is the UTC date, which flips at 1-2am in Paris. */
export function localDay(date) {
    const pad = (n) => String(n).padStart(2, '0');
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

/**
 * `days` are active days as YYYY-MM-DD. `current` counts back from today, or from yesterday while today
 * is not done yet, so the streak does not read 0 every morning. `best` is the longest run of days.
 */
export function streak(days, today) {
    const active = new Set(days);
    let current = 0;
    let day = active.has(today) ? today : addDays(today, -1);
    while (active.has(day)) {
        current++;
        day = addDays(day, -1);
    }

    let best = 0;
    let run = 0;
    let previous = null;
    for (const day of [...active].sort()) {
        run = previous !== null && addDays(previous, 1) === day ? run + 1 : 1;
        best = Math.max(best, run);
        previous = day;
    }
    return { current, best };
}

/** Date arithmetic on YYYY-MM-DD, done in UTC to stay clear of daylight saving hours. */
function addDays(day, offset) {
    const [year, month, date] = day.split('-').map(Number);
    return new Date(Date.UTC(year, month - 1, date + offset)).toISOString().slice(0, 10);
}

/** 0% and 100% are only shown when exact: 1 of 953 reads 1%, and 952 of 953 reads 99%. */
export function percent(part, total) {
    if (part === 0) return '0%';
    if (part === total) return '100%';
    return `${Math.min(99, Math.max(1, Math.round((100 * part) / total)))}%`;
}
