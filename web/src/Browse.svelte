<script>
    import { onMount } from 'svelte';
    import { randomIndex } from './lib/random.js';
    import { answers, flagged, toggleFlag } from './lib/saved.js';
    import Question from './Question.svelte';

    let { ids, numbers, startIndex, questions, theme, onquit } = $props();

    // svelte-ignore state_referenced_locally
    let index = $state(startIndex);
    let visit = $state(0); // remounts Question, even when there is only one
    let seen = []; // the indexes before this one, for Prev

    const id = $derived(ids[index]);
    const lastCorrect = $derived(answers.get(id)?.correct); // null when done before results were saved

    onMount(() => window.scrollTo(0, 0));

    function show(to) {
        index = (to + ids.length) % ids.length;
        visit++;
        window.scrollTo(0, 0);
    }

    function advance(to) {
        seen.push(index);
        show(to);
    }

    function previous() {
        show(seen.pop() ?? index - 1);
    }
</script>

<main>
    <header>
        <button class="link" onclick={() => onquit(id)}>Back</button>
        {#if questions[id].decider === 'opponent'}<span class="pill">Opponent's decision</span>{/if}
        {#if answers.has(id)}
            <span class="pill" class:right={lastCorrect === true} class:wrong={lastCorrect === false}>
                {lastCorrect === false ? '✗' : '✓'} Done
            </span>
        {/if}
        <button class="flag" aria-label="Flag" aria-pressed={flagged.has(id)} onclick={() => toggleFlag(id)}>
            {flagged.has(id) ? '⚑' : '⚐'}
        </button>
        <span class="muted">#{numbers.get(id)}</span>
    </header>
    {#key visit}
        <Question {id} question={questions[id]} {theme} />
    {/key}
    <nav>
        <button onclick={previous}>‹ Prev</button>
        <button onclick={() => advance(randomIndex(ids, answers, index))}>Random</button>
        <button onclick={() => advance(index + 1)}>Next ›</button>
    </nav>
</main>

<style>
    header {
        justify-content: flex-start;
        gap: 6px;
    }

    .flag {
        min-width: 32px;
        min-height: 44px;
        margin-left: auto;
        color: var(--color-primary);
        font-size: 24px;
    }

    nav {
        position: sticky;
        bottom: 0;
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        gap: 8px;
        margin-top: auto;
        padding: 8px 0 calc(env(safe-area-inset-bottom) + 8px);
        background: var(--color-page);
    }

    nav button {
        min-height: 52px;
        border: 2px solid var(--color-border);
        border-radius: 12px;
        background: var(--color-surface);
    }
</style>
