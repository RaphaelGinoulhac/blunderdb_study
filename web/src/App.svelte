<script>
    import { applyThemeTokens } from './board/blunderdb/themes.js';
    import { flagged } from './lib/saved.js';
    import { answer, startSession } from './lib/session.js';
    import Browse from './Browse.svelte';
    import Collection from './Collection.svelte';
    import ProgressLabel from './ProgressLabel.svelte';
    import Question from './Question.svelte';

    let quiz = $state.raw(null);
    let error = $state('');
    let collectionName = $state(''); // the one picked on the first screen
    let browsing = $state.raw(null); // question ids
    let session = $state.raw(null);
    let theme = $state.raw(applyThemeTokens('system'));
    let asked = $state(0); // remounts Question, even when the same position comes back

    const collections = $derived(quiz ? withAllAndFlagged(quiz) : []);
    const collection = $derived(collections.find((c) => c.name === collectionName));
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

    function withAllAndFlagged({ collections, questions }) {
        const all = [...new Set(collections.flatMap((c) => c.questionIds))];
        return [
            ...collections,
            { name: 'All', questionIds: all },
            { name: 'Flagged', questionIds: [...flagged].filter((id) => questions[id]) }
        ];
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
{:else if browsing}
    <Browse ids={browsing} questions={quiz.questions} {theme} onquit={() => (browsing = null)} />
{:else if !collection}
    <main>
        <h1>Blunders</h1>
        <div class="list">
            {#each collections as item}
                <button onclick={() => (collectionName = item.name)}>
                    <ProgressLabel name={item.name} ids={item.questionIds} />
                </button>
            {/each}
        </div>
    </main>
{:else if !session}
    <Collection
        {collection}
        questions={quiz.questions}
        onquiz={(ids) => (session = startSession(ids))}
        onbrowse={(ids) => (browsing = ids)}
        onback={() => (collectionName = '')}
    />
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
            <Question id={session.queue[0]} question={quiz.questions[session.queue[0]]} {theme} onnext={next} />
        {/key}
    </main>
{/if}
