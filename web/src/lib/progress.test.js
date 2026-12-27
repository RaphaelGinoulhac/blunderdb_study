import { expect, test } from 'vitest';
import { countProgress, hasFailed, percent } from './progress.js';

test('counts the latest answers of the given positions only', () => {
    const answers = new Map([
        ['a', { correct: true }],
        ['b', { correct: false }],
        ['c', { correct: null }],
        ['elsewhere', { correct: true }]
    ]);
    expect(countProgress(['a', 'b', 'c', 'd'], answers)).toEqual({ done: 3, correct: 1, incorrect: 1, unknown: 1 });
    expect(countProgress(['d'], answers)).toEqual({ done: 0, correct: 0, incorrect: 0, unknown: 0 });
});

test('a failure is remembered after a correct answer', () => {
    expect(hasFailed({ correct: false })).toBe(true);
    expect(hasFailed({ correct: true, failed: true })).toBe(true);
    expect(hasFailed({ correct: true, failed: false })).toBe(false);
    expect(hasFailed({ correct: null })).toBe(false);
    expect(hasFailed(undefined)).toBe(false);
});

test('0% and 100% are only shown when exact', () => {
    expect([percent(0, 953), percent(1, 953), percent(952, 953), percent(953, 953)]).toEqual(['0%', '1%', '99%', '100%']);
    expect(percent(2, 3)).toBe('67%');
});
