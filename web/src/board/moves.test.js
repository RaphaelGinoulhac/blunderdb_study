import { expect, test } from 'vitest';
import { moveSteps } from './moves.js';

const path = (notation) => moveSteps(notation).map(({ from, to }) => [from, to]);

test('reads plain, repeated, bar and bearing-off moves', () => {
    expect(path('13/11(2) 6/4*')).toEqual([[13, 11], [13, 11], [6, 4]]);
    expect(path('bar/22* 6/off')).toEqual([[25, 22], [6, -1]]);
});

test('splits a chained move at every point it touches', () => {
    expect(path('24/18*/13')).toEqual([[24, 18], [18, 13]]);
    expect(path('24/22/20(2)')).toEqual([[24, 22], [24, 22], [22, 20], [22, 20]]);
});
