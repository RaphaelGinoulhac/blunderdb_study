// blunderDB draws a resting cube left of the board. Here it sits on the bar, so the board can take the full width.
import { fittedTextSize } from './blunderdb/boardScene.js';

/** On the bar: in the middle, or at the owner's edge. An offered cube is in the middle of the left half. */
function cubeCenter({ originX, originY, checkerSize }, owner, offered) {
    if (offered) return { x: originX - 3.5 * checkerSize, y: originY };
    if (owner === 0) return { x: originX, y: originY + 5 * checkerSize };
    if (owner === 1) return { x: originX, y: originY - 5 * checkerSize };
    return { x: originX, y: originY };
}

export function drawCube(two, geometry, colors, cube, offered) {
    const { x, y } = cubeCenter(geometry, cube.owner, offered);
    const size = 0.86 * geometry.checkerSize;

    const box = two.makeRectangle(x, y, size, size);
    box.fill = colors.cube;
    box.stroke = colors.border;
    box.linewidth = 2.5;

    const face = String(2 ** cube.value);
    const text = two.makeText(face, x, y + 0.05 * size);
    text.size = fittedTextSize([face], 0.9 * size, 0.75 * size);
    text.alignment = 'center';
    text.baseline = 'middle';
    text.weight = 'bold';
    text.fill = colors.diceDot;
}
