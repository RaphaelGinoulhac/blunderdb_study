<script>
    import { countProgress, percent } from './lib/progress.js';
    import { answers } from './lib/saved.js';

    /** A list button's content: its name, how many positions are done, and a bar of the results. */
    let { name, ids } = $props();

    const progress = $derived(countProgress(ids, answers));
    const scored = $derived(progress.correct + progress.incorrect);
</script>

<span class="label">
    <span class="line">
        <span>{name}</span>
        <span class="muted">{progress.done} / {ids.length}</span>
    </span>
    <span class="line">
        <span class="bar" aria-hidden="true">
            {#each ['correct', 'incorrect', 'unknown'] as result}
                {#if progress[result] > 0}
                    <span class={result} style:width={`${(100 * progress[result]) / ids.length}%`}></span>
                {/if}
            {/each}
        </span>
        <small class="muted">{scored > 0 ? `${percent(progress.correct, scored)} correct` : ''}</small>
    </span>
</span>

<style>
    .label {
        flex: 1;
        display: grid;
        gap: 4px;
    }

    .line {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 12px;
    }

    .bar {
        flex: 1;
        display: flex;
        height: 8px;
        overflow: hidden;
        border-radius: 4px;
        background: color-mix(in srgb, var(--color-text) 12%, transparent);
    }

    .bar span {
        min-width: 3px; /* one answer out of 953 is still visible */
    }

    .correct {
        background: var(--color-success);
    }

    .incorrect {
        background: var(--color-danger);
    }

    .unknown {
        background: color-mix(in srgb, var(--color-text) 45%, transparent);
    }

    /* The same width on every row, so that the bars can be compared. */
    small {
        width: 92px;
        min-height: 14px;
        text-align: right;
        white-space: nowrap;
        font-size: 14px;
        line-height: 1;
    }
</style>
