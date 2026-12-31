import { expect, test } from 'vitest';
import { countProgress, hasFailed, localDay, percent, streak } from './progress.js';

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

test('the streak counts back from today, or from yesterday while today is not done', () => {
    const days = ['2026-12-29', '2026-12-30', '2026-12-31'];
    expect(streak(days, '2026-12-31').current).toBe(3);
    expect(streak(days, '2027-01-01').current).toBe(3);
    expect(streak(days, '2027-01-02').current).toBe(0);
    expect(streak([], '2026-12-31')).toEqual({ current: 0, best: 0 });
});

test('the best streak is the longest run, across months and clock changes', () => {
    const days = ['2026-12-10', '2026-03-28', '2026-03-29', '2026-03-30', '2026-04-01'];
    expect(streak(days, '2026-12-10')).toEqual({ current: 1, best: 3 });
});

test('the day is the local one', () => {
    expect(localDay(new Date(2026, 0, 5, 0, 30))).toBe('2026-01-05');
});
