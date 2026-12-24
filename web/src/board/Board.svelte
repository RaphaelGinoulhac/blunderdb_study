<script>
    import Two from 'two.js';
    import { boardMetrics, computePipCount } from './blunderdb/boardGeometry.js';
    import { applyPalette, defaultBoardConfig } from './blunderdb/boardConfig.js';
    import {
        drawCheckers,
        drawFrame,
        drawStaticScene,
        setPageInk
    } from './blunderdb/boardScene.js';
    import { drawArrows } from './arrows.js';
    import { drawCube } from './cube.js';
    import { moveSteps } from './moves.js';
    import { BOARD_COLORS } from './palette.js';

    /**
     * The player deciding is player 0, drawn at the bottom.
     * `move` is drawn as arrows. `offered` puts the cube on the board, as after a double.
     */
    let { position, theme, move = '', offered = false } = $props();

    // Drawn at a fixed size and scaled by CSS.
    const WIDTH = 520;
    const HEIGHT = 500;
    const BOARD_SHARE = 0.99;

    let container;

    const pips = $derived(computePipCount(position));

    function scoreText(away) {
        if (away === -1) return 'Money game';
        if (away === 0) return '1 away, post-Crawford';
        if (away === 1) return '1 away, Crawford';
        return `${away} away`;
    }

    $effect(() => {
        const cfg = applyPalette(defaultBoardConfig(), BOARD_COLORS);
        cfg.widthFactor = BOARD_SHARE;
        setPageInk(theme.ui['--color-text']);

        const geometry = boardMetrics(WIDTH, HEIGHT, cfg.widthFactor);
        const two = new Two({ type: Two.Types.svg, width: WIDTH, height: HEIGHT });
        drawStaticScene(two, geometry, cfg, false);
        drawCube(two, geometry, BOARD_COLORS, position.cube, offered);
        drawCheckers(two, geometry, cfg, position);
        if (move) drawArrows(two, geometry, cfg, position, moveSteps(move));
        drawFrame(two, geometry, cfg);
        two.update();

        const svg = two.renderer.domElement;
        svg.setAttribute('viewBox', `0 0 ${WIDTH} ${HEIGHT}`);
        container.replaceChildren(svg);
    });
</script>

{#snippet player(name, side, pipCount)}
    <div class="player">
        <span><strong>{name}</strong> · {scoreText(position.score[side])}</span>
        <span>
            {#if position.board.bearoff[side] > 0}{position.board.bearoff[side]} off ·{/if}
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

    /* Edge to edge: cancels the page's side padding. */
    .board {
        margin-inline: calc(-1 * var(--page-padding));
    }

    .board :global(svg) {
        display: block;
        width: 100%;
        height: auto;
    }
</style>
