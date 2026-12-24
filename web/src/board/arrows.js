// Thinner than blunderDB's own move arrows, which cover the checkers on a phone.
import { BEAROFF_POINT, stackSlotCenter } from './blunderdb/boardScene.js';

const COLOR = '#1d5fd1';
const HALO = '#ffffff';

/** Draws one arrow per step, each leaving from the top of its stack after the previous steps. */
export function drawArrows(two, geometry, cfg, position, steps) {
    const counts = Object.fromEntries(position.board.points.map((point, i) => [i, point.checkers]));
    counts[BEAROFF_POINT] = 0;

    for (const { from, to } of steps) {
        const start = stackSlotCenter(geometry, cfg, from, Math.min(Math.max(counts[from] - 1, 0), 4));
        const end = to === BEAROFF_POINT ? bearoffEdge(geometry) : stackSlotCenter(geometry, cfg, to, Math.min(counts[to], 4));
        counts[from] = Math.max(counts[from] - 1, 0);
        counts[to] += 1;
        if (start && end) drawArrow(two, geometry.checkerSize, start, end);
    }
}

/** The board fills the drawing, so a checker borne off points at the right edge, not at a tray. */
function bearoffEdge({ originX, originY, boardWidth }) {
    return { x: originX + boardWidth / 2, y: originY };
}

function drawArrow(two, checkerSize, start, end) {
    const length = Math.hypot(end.x - start.x, end.y - start.y);
    if (length < 1) return;
    const dx = (end.x - start.x) / length;
    const dy = (end.y - start.y) / length;
    const headLength = checkerSize * 0.35;
    const headWidth = checkerSize * 0.2;
    const baseX = end.x - headLength * dx;
    const baseY = end.y - headLength * dy;

    const shaft = (color, width) => {
        const line = two.makeLine(start.x, start.y, baseX, baseY);
        line.stroke = color;
        line.linewidth = width;
        line.cap = 'round';
    };
    shaft(HALO, checkerSize * 0.17);
    shaft(COLOR, checkerSize * 0.09);

    const head = two.makePath(end.x, end.y, baseX - headWidth * dy, baseY + headWidth * dx, baseX + headWidth * dy, baseY - headWidth * dx);
    head.fill = COLOR;
    head.stroke = HALO;
    head.linewidth = 1.5;

    const origin = two.makeCircle(start.x, start.y, checkerSize * 0.11);
    origin.fill = COLOR;
    origin.stroke = HALO;
    origin.linewidth = 1.5;
}
