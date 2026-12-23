<script>
    import { applyThemeTokens } from './board/blunderdb/themes.js';
    import { answer, startSession } from './lib/session.js';
    import Question from './Question.svelte';

    let quiz = $state.raw(null);
    let error = $state('');
    let session = $state.raw(null);
    let theme = $state.raw(applyThemeTokens('system'));
    let asked = $state(0); // remounts Question, even when the same position comes back

    const allIds = $derived(quiz ? Object.keys(quiz.questions).map(Number) : []);
    const firstTry = $derived(session ? session.total - session.missed.length : 0);

    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        theme = applyThemeTokens('system');
    });

    loadQuiz();

    async function loadQuiz() {
        try {
            const response = await fetch('./quiz.json');
            if (!response.ok) throw new Error(`HTTP ${response.status}`);
            quiz = await response.json();
        } catch (e) {
            error = `Could not load the quiz (${e.message}).`;
        }
    }

    function next(correct) {
        session = answer(session, correct);
        asked++;
    }
</script>

{#if error}
    <main class="centered">
        <p>{error}</p>
        <button class="primary" onclick={() => location.reload()}>Try again</button>
    </main>
{:else if !quiz}
    <main class="centered"><p>Loading…</p></main>
{:else if !session}
    <main>
        <h1>Blunders</h1>
        <div class="list">
            {#each quiz.collections as collection}
                <button onclick={() => (session = startSession(collection.questionIds))}>
                    <span>{collection.name}</span><span class="muted">{collection.questionIds.length}</span>
                </button>
            {/each}
            {#if quiz.collections.length > 1}
                <button onclick={() => (session = startSession(allIds))}>
                    <span>All</span><span class="muted">{allIds.length}</span>
                </button>
            {/if}
        </div>
    </main>
{:else if session.queue.length === 0}
    <main class="centered">
        <p class="score">{firstTry} / {session.total}</p>
        <p class="muted">right on the first try</p>
        <button class="primary" onclick={() => (session = null)}>Done</button>
    </main>
{:else}
    <main>
        <header>
            <button class="link" onclick={() => (session = null)}>Quit</button>
            <span class="muted">{session.queue.length} left</span>
        </header>
        {#key asked}
            <Question question={quiz.questions[session.queue[0]]} {theme} onnext={next} />
        {/key}
    </main>
{/if}
