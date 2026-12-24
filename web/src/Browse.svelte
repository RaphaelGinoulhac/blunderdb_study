<script>
    import Question from './Question.svelte';
    import { randomOtherIndex } from './lib/session.js';

    let { ids, questions, theme, onquit } = $props();

    let index = $state(0);
    let visit = $state(0); // remounts Question, even when there is only one

    function go(to) {
        index = (to + ids.length) % ids.length;
        visit++;
        window.scrollTo(0, 0);
    }
</script>

<main>
    <header>
        <button class="link" onclick={onquit}>Back</button>
        <span class="muted">{index + 1} / {ids.length}</span>
    </header>
    {#key visit}
        <Question id={ids[index]} question={questions[ids[index]]} {theme} />
    {/key}
    <nav>
        <button onclick={() => go(index - 1)}>‹ Prev</button>
        <button onclick={() => go(randomOtherIndex(index, ids.length))}>Random</button>
        <button onclick={() => go(index + 1)}>Next ›</button>
    </nav>
</main>

<style>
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
