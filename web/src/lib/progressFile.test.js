import { expect, test } from 'vitest';
import { progressFromText, progressToText } from './progressFile.js';

const date = '2026-12-25T10:00:00.000Z';
const flagged = new Set(['a', 'lea/b']);
const answers = new Map([['a', { correct: false, date }], ['b', { correct: true, date, failed: true }], ['c', { correct: null, date: null }]]);
const notes = new Map([['a', { text: 'Blot in the board, "no" double', date }]]);
const saved = { flagged, answers, notes };

test('an exported file reads back the same', () => {
    const progress = progressFromText(progressToText(saved, date));
    expect(progress.exportedAt).toBe(date);
    expect(new Set(progress.flagged)).toEqual(flagged);
    expect(new Map(Object.entries(progress.answers))).toEqual(answers);
    expect(new Map(Object.entries(progress.notes))).toEqual(notes);
});

test('anything else is refused', () => {
    const file = JSON.parse(progressToText(saved, date));
    const broken = [
        'not json',
        'null',
        '{"collections":[]}',
        JSON.stringify({ ...file, version: 2 }),
        JSON.stringify({ ...file, flagged: [1] }),
        JSON.stringify({ ...file, answers: [] }),
        JSON.stringify({ ...file, answers: { a: true } }),
        JSON.stringify({ ...file, answers: { a: { correct: true, date, failed: 'yes' } } }),
        JSON.stringify({ ...file, notes: { a: 'text' } })
    ];
    for (const text of broken) expect(() => progressFromText(text), text).toThrow();
});
