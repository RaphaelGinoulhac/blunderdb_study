import { expect, test } from 'vitest';
import { progressFromText, progressToText } from './progressFile.js';

const date = '2026-12-25T10:00:00.000Z';
const flagged = new Set(['a', 'lea/b']);
const answers = new Map([['a', { correct: false, date }], ['c', { correct: null, date: null }]]);

test('an exported file reads back the same', () => {
    const progress = progressFromText(progressToText(flagged, answers, date));
    expect(progress.exportedAt).toBe(date);
    expect(new Set(progress.flagged)).toEqual(flagged);
    expect(new Map(Object.entries(progress.answers))).toEqual(answers);
});

test('anything else is refused', () => {
    const file = JSON.parse(progressToText(flagged, answers, date));
    const broken = [
        'not json',
        'null',
        '{"collections":[]}',
        JSON.stringify({ ...file, version: 2 }),
        JSON.stringify({ ...file, flagged: [1] }),
        JSON.stringify({ ...file, answers: [] }),
        JSON.stringify({ ...file, answers: { a: true } })
    ];
    for (const text of broken) expect(() => progressFromText(text), text).toThrow();
});
