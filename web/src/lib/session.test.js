import { expect, test } from 'vitest';
import { answer, randomOtherIndex, startSession } from './session.js';

test('a session asks every question once when all answers are right', () => {
    let session = startSession([1, 2, 3]);
    expect([...session.queue].sort()).toEqual([1, 2, 3]);
    for (let i = 0; i < 3; i++) session = answer(session, true);
    expect(session.queue).toEqual([]);
    expect(session.missed).toEqual([]);
});

test('a missed question returns at the end until answered right, and counts as one miss', () => {
    let session = { queue: [1, 2], total: 2, missed: [] };
    session = answer(session, false);
    expect(session.queue).toEqual([2, 1]);
    session = answer(session, true);
    session = answer(session, false);
    expect(session.queue).toEqual([1]);
    session = answer(session, true);
    expect(session.queue).toEqual([]);
    expect(session.missed).toEqual([1]);
});

test('random browsing always lands on another question', () => {
    for (let i = 0; i < 50; i++) {
        const index = randomOtherIndex(2, 3);
        expect([0, 1]).toContain(index);
    }
    expect(randomOtherIndex(0, 1)).toBe(0);
});
