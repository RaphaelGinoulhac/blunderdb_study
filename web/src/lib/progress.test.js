import { expect, test } from 'vitest';
import { progressText } from './progress.js';

test('correct is a share of the answered questions, not of all of them', () => {
    const answers = new Map([['a', true], ['b', false], ['elsewhere', true]]);
    expect(progressText(['a', 'b', 'c', 'd'], answers)).toBe('50% done · 50% correct');
    expect(progressText(['c', 'd'], answers)).toBe('0% done');
});

test('an answer with an unknown result counts as done only', () => {
    expect(progressText(['a', 'b'], new Map([['a', null]]))).toBe('50% done');
    expect(progressText(['a', 'b'], new Map([['a', null], ['b', true]]))).toBe('100% done · 100% correct');
});

test('0% and 100% are only shown when exact', () => {
    const ids = Array.from({ length: 953 }, (_, i) => String(i));
    expect(progressText(ids, new Map([['0', false]]))).toBe('1% done · 0% correct');
    expect(progressText(ids, new Map(ids.slice(1).map((id) => [id, true])))).toBe('99% done · 100% correct');
});
