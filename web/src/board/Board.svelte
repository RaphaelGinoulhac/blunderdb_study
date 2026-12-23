<script>
    import Two from 'two.js';
    import { boardMetrics, computePipCount, mirrorPosition } from './blunderdb/boardGeometry.js';
    import { applyPalette, defaultBoardConfig } from './blunderdb/boardConfig.js';
    import {
        drawCheckers,
        drawDice,
        drawDoublingCube,
        drawFrame,
        drawMoveArrows,
        drawStaticScene,
        setBoardMarks,
        setPageInk
    } from './blunderdb/boardScene.js';
    import { marksForBoard } from './blunderdb/themes.js';
    import { moveSteps } from './moves.js';
    import { BOARD_COLORS } from './palette.js';

    /** `move` is drawn as arrows. `offered` puts the cube on the board, as after a double. */
    let { position, theme, move = '', offered = false } = $props();

    // Drawn at a fixed size and scaled by CSS.
    const WIDTH = 520;
    const HEIGHT = 390;
    const BOARD_SHARE = 0.76;

    let container;

    // The player to decide is at the bottom, which is side 0 once drawn.
    const shown = $derived(position.player_on_roll === 1 ? mirrorPosition(position) : position);
    const pips = $derived(computePipCount(shown));

    function scoreText(away) {
        if (away === -1) return 'Money game';
        if (away === 0) return '1 away, post-Crawford';
        if (away === 1) return '1 away, Crawford';
        return `${away} away`;
    }

    $effect(() => {
        const cfg = applyPalette(defaultBoardConfig(), BOARD_COLORS);
        cfg.widthFactor = BOARD_SHARE;
        setBoardMarks(marksForBoard(theme.marks, BOARD_COLORS));
        setPageInk(theme.ui['--color-text']);

        const geometry = boardMetrics(WIDTH, HEIGHT, cfg.widthFactor);
        const two = new Two({ type: Two.Types.svg, width: WIDTH, height: HEIGHT });
        drawStaticScene(two, geometry, cfg, false);
        drawDoublingCube(two, geometry, cfg, shown, offered);
        drawCheckers(two, geometry, cfg, shown);
        if (shown.decision_type === 0) drawDice(two, geometry, cfg, shown);
        if (move) drawMoveArrows(two, geometry, cfg, shown, moveSteps(move));
        drawFrame(two, geometry, cfg);
        two.update();

        const svg = two.renderer.domElement;
        svg.setAttribute('viewBox', `0 0 ${WIDTH} ${HEIGHT}`);
        container.replaceChildren(svg);
    });
</script>

{#snippet player(name, side, pipCount)}
    <div class="player">
        <span><strong>{name}</strong> · {scoreText(shown.score[side])}</span>
        <span>
            {#if shown.board.bearoff[side] > 0}{shown.board.bearoff[side]} off ·{/if}
            pip {pipCount}
        </span>
    </div>
{/snippet}

<div>
    {@render player('Opponent', 1, pips.pipCount2)}
    <div class="board" bind:this={container}></div>
    {@render player('You', 0, pips.pipCount1)}
</div>

<style>
    .player {
        display: flex;
        justify-content: space-between;
    }

    .board :global(svg) {
        display: block;
        width: 100%;
        height: auto;
    }
</style>
