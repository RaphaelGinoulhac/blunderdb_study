import { expect, test } from 'vitest';
import { filterByKind } from './filters.js';

const questions = { 1: { kind: 'double' }, 2: { kind: 'take' }, 3: { kind: 'double' } };

test('keeps the collection order', () => {
    expect(filterByKind([3, 2, 1], questions, 'all')).toEqual([3, 2, 1]);
    expect(filterByKind([3, 2, 1], questions, 'double')).toEqual([3, 1]);
    expect(filterByKind([3, 2, 1], questions, 'checker')).toEqual([]);
});
