import { expect, test } from 'vitest';
import { randomIndex } from './random.js';

const draws = (...args) => new Set(Array.from({ length: 100 }, () => randomIndex(...args)));

test('random picks a question that is not done, other than the current one', () => {
    const answers = new Map([['a', true], ['b', false]]);
    expect(draws(['a', 'b', 'c', 'd'], answers, 3)).toEqual(new Set([2]));
    expect(draws(['a', 'b', 'c', 'd'], answers)).toEqual(new Set([2, 3]));
});

test('random picks any other question once they are all done', () => {
    const answers = new Map([['a', true], ['b', false], ['c', null]]);
    expect(draws(['a', 'b', 'c'], answers, 0)).toEqual(new Set([1, 2]));
});

test('random stays on the only question', () => {
    expect(randomIndex(['a'], new Map(), 0)).toBe(0);
});
