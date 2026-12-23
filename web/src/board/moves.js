import { parseMoveNotation } from './blunderdb/boardGeometry.js';

/** The steps of a move. blunderDB's parser reads "24/18" but not "24/18*\/13", so chains are split first. */
export function moveSteps(notation) {
    return parseMoveNotation(notation.split(/\s+/).map(splitChain).join(' '));
}

/** "24/18*\/13(2)" becomes "24/18(2) 18/13(2)". */
function splitChain(part) {
    const [, path, repeat] = part.replaceAll('*', '').match(/^([^(]*)(.*)$/);
    const points = path.split('/');
    return points
        .slice(1)
        .map((to, i) => `${points[i]}/${to}${repeat}`)
        .join(' ');
}
