// What this device remembers: flagged and done question ids. Nothing leaves the browser.
import { SvelteSet } from 'svelte/reactivity';

const PREFIX = 'blunder-quiz-';

export const flagged = load('flagged');
export const done = load('done');

export function toggleFlag(id) {
    if (!flagged.delete(id)) flagged.add(id);
    save('flagged', flagged);
}

export function markDone(id) {
    done.add(id);
    save('done', done);
}

function load(name) {
    try {
        return new SvelteSet(JSON.parse(localStorage.getItem(PREFIX + name)) ?? []);
    } catch {
        return new SvelteSet(); // storage blocked or unreadable
    }
}

function save(name, ids) {
    try {
        localStorage.setItem(PREFIX + name, JSON.stringify([...ids]));
    } catch {
        // storage blocked or full: kept until the app closes
    }
}
