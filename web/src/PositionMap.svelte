<script>
    import { onMount } from 'svelte';
    import { hasFailed } from './lib/progress.js';
    import { answers, flagged } from './lib/saved.js';

    /** One numbered cell per position, coloured by the latest answer, with a red border when ever failed. `lastSeenId` is scrolled into view. */
    let { ids, numbers, lastSeenId, onpick } = $props();

    let map;

    onMount(() => {
        const lastSeen = map.querySelector('.last-seen');
        if (lastSeen) lastSeen.scrollIntoView({ block: 'center' });
        else window.scrollTo(0, 0);
    });

    function status(id) {
        if (!answers.has(id)) return 'unanswered';
        const { correct } = answers.get(id);
        if (correct === null) return 'done';
        return correct ? 'correct' : 'incorrect';
    }
</script>

<div class="map" bind:this={map}>
    {#each ids as id, index (id)}
        <button
            class={status(id)}
            class:failed={hasFailed(answers.get(id))}
            class:last-seen={id === lastSeenId}
            aria-label={`Position ${numbers.get(id)}, ${status(id)}${status(id) === 'correct' && hasFailed(answers.get(id)) ? ', failed before' : ''}${flagged.has(id) ? ', flagged' : ''}`}
            onclick={() => onpick(index)}
        >
            {numbers.get(id)}
            {#if flagged.has(id)}<span class="flag-mark">⚑</span>{/if}
        </button>
    {/each}
</div>

<style>
    .map {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(44px, 1fr));
        gap: 6px;
    }

    button {
        position: relative;
        height: 44px;
        border: 1px solid var(--color-border);
        border-radius: 8px;
        background: var(--color-surface);
        color: var(--color-text-muted);
        font-size: 15px;
        font-variant-numeric: tabular-nums;
    }

    .correct,
    .incorrect,
    .done {
        color: var(--color-text);
    }

    .correct {
        border-color: var(--color-success);
        background: color-mix(in srgb, var(--color-success) 28%, var(--color-surface));
    }

    .incorrect {
        border-color: var(--color-danger);
        background: color-mix(in srgb, var(--color-danger) 28%, var(--color-surface));
    }

    .done {
        background: color-mix(in srgb, var(--color-text) 15%, var(--color-surface));
    }

    .failed {
        border: 2px solid var(--color-danger);
    }

    .last-seen {
        outline: 3px solid var(--color-primary);
    }

    .flag-mark {
        position: absolute;
        top: 0;
        right: 3px;
        color: var(--color-primary);
        font-size: 11px;
    }
</style>
