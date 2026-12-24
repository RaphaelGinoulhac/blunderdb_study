// What this device remembers: flagged questions and the latest answers. Nothing leaves the browser.
import { SvelteMap, SvelteSet } from 'svelte/reactivity';

const PREFIX = 'blunder-quiz-';

export const flagged = new SvelteSet(load('flagged') ?? []);

/** Question id to whether the latest answer was correct. A question in here is "done". */
export const answers = new SvelteMap(load('answers') ?? doneBeforeResultsWereSaved());

export function toggleFlag(id) {
    if (!flagged.delete(id)) flagged.add(id);
    save('flagged', [...flagged]);
}

export function saveAnswer(id, correct) {
    answers.set(id, correct);
    save('answers', [...answers]);
}

/** The first version only saved which questions were done, so their result is unknown (null). */
function doneBeforeResultsWereSaved() {
    return (load('done') ?? []).map((id) => [id, null]);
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
