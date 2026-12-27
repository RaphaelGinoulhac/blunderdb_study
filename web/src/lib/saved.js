// What this device remembers: flagged questions, the latest answers and notes. It only leaves the browser through an export.
import { SvelteMap, SvelteSet } from 'svelte/reactivity';
import { hasFailed } from './progress.js';

const PREFIX = 'blunder-quiz-';

export const flagged = new SvelteSet(load('flagged') ?? []);

/** Question id to its latest answer: { correct, date, failed }. A question in here is "done". `failed`: wrong at least once. */
export const answers = new SvelteMap((load('answers') ?? doneBeforeResultsWereSaved()).map(withDate));

/** Question id to the note written on this device: { text, date }. */
export const notes = new SvelteMap(load('notes') ?? []);

export function toggleFlag(id) {
    if (!flagged.delete(id)) flagged.add(id);
    save('flagged', [...flagged]);
}

export function saveAnswer(id, correct) {
    const failed = !correct || hasFailed(answers.get(id));
    answers.set(id, { correct, date: new Date().toISOString(), failed });
    save('answers', [...answers]);
}

/** An empty note is removed. */
export function saveNote(id, text) {
    if (text.trim() === '') notes.delete(id);
    else notes.set(id, { text, date: new Date().toISOString() });
    save('notes', [...notes]);
}

/** Drops everything on this device in favour of an imported file. */
export function replaceProgress(progress) {
    flagged.clear();
    for (const id of progress.flagged) flagged.add(id);
    answers.clear();
    for (const [id, answer] of Object.entries(progress.answers)) answers.set(id, answer);
    notes.clear();
    for (const [id, note] of Object.entries(progress.notes)) notes.set(id, note);
    save('flagged', [...flagged]);
    save('answers', [...answers]);
    save('notes', [...notes]);
}

/** The first version only saved which questions were done, so their result is unknown (null). */
function doneBeforeResultsWereSaved() {
    return (load('done') ?? []).map((id) => [id, null]);
}

/** The second version saved true, false or null, without a date. */
function withDate([id, saved]) {
    const hasDate = saved !== null && typeof saved === 'object';
    return [id, hasDate ? saved : { correct: saved, date: null }];
}

function load(name) {
    try {
        return JSON.parse(localStorage.getItem(PREFIX + name));
    } catch {
        return null; // storage blocked or unreadable
    }
}

function save(name, value) {
    try {
        localStorage.setItem(PREFIX + name, JSON.stringify(value));
    } catch {
        // storage blocked or full: kept until the app closes
    }
}
