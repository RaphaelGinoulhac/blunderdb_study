<script>
    import { applyThemeTokens } from './board/blunderdb/themes.js';
    import { hasFailed } from './lib/progress.js';
    import { answers, flagged, notes } from './lib/saved.js';
    import Browse from './Browse.svelte';
    import Collection from './Collection.svelte';
    import ProgressLabel from './ProgressLabel.svelte';
    import ProgressTransfer from './ProgressTransfer.svelte';
    import Streak from './Streak.svelte';

    let quiz = $state.raw(null);
    let error = $state('');
    let collectionName = $state(''); // the one picked on the first screen
    let kind = $state('all'); // the type filter, kept while browsing
    let browsing = $state.raw(null); // what Collection opened: { ids, numbers, startIndex }
    let lastSeenId = $state(null);
    let theme = $state.raw(applyThemeTokens('system'));

    const groups = $derived(quiz ? groupsAcross(quiz) : []);
    const collection = $derived(quiz && [...quiz.collections, ...groups].find((c) => c.name === collectionName));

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

    /** Shown like collections, but made of positions from all of them. */
    function groupsAcross({ collections, questions }) {
        const all = [...new Set(collections.flatMap((c) => c.questionIds))];
        return [
            { name: 'All', questionIds: all },
            { name: 'Flagged', questionIds: [...flagged].filter((id) => questions[id]) },
            { name: 'Failed at least once', questionIds: all.filter((id) => hasFailed(answers.get(id))) },
            { name: 'With Comment', questionIds: all.filter((id) => notes.has(id) || hasUsefulComment(id, questions)) }
        ];
    }

    /** Every position of the "reference" collection has a comment, but not an informative one. */
    function hasUsefulComment(id, questions) {
        return questions[id].comment && !id.startsWith('reference/');
    }

    function openCollection(name) {
        collectionName = name;
        kind = 'all';
        lastSeenId = null;
    }

    function closeBrowse(id) {
        browsing = null;
        lastSeenId = id;
    }
</script>

{#snippet list(items)}
    <div class="list">
        {#each items as item}
            <button onclick={() => openCollection(item.name)}>
                <ProgressLabel name={item.name} ids={item.questionIds} />
            </button>
        {/each}
    </div>
{/snippet}

{#if error}
    <main class="centered">
        <p>{error}</p>
        <button class="primary" onclick={() => location.reload()}>Try again</button>
    </main>
{:else if !quiz}
    <main class="centered"><p>Loading…</p></main>
{:else if browsing}
    <Browse {...browsing} questions={quiz.questions} {theme} onquit={closeBrowse} />
{:else if !collection}
    <main>
        <h1>Blunders</h1>
        <Streak />
        {@render list(quiz.collections)}
        <hr />
        {@render list(groups)}
        <ProgressTransfer />
    </main>
{:else}
    <Collection
        {collection}
        questions={quiz.questions}
        bind:kind
        {lastSeenId}
        onbrowse={(opened) => (browsing = opened)}
        onback={() => (collectionName = '')}
    />
{/if}

<style>
    hr {
        width: 100%;
        margin: 4px 0;
        border: 0;
        border-top: 2px solid var(--color-border);
    }
</style>
