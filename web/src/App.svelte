<script>
    import { applyThemeTokens } from './board/blunderdb/themes.js';
    import { flagged } from './lib/saved.js';
    import Browse from './Browse.svelte';
    import Collection from './Collection.svelte';
    import ProgressLabel from './ProgressLabel.svelte';
    import ProgressTransfer from './ProgressTransfer.svelte';

    let quiz = $state.raw(null);
    let error = $state('');
    let collectionName = $state(''); // the one picked on the first screen
    let kind = $state('all'); // the type filter, kept while browsing
    let browsing = $state.raw(null); // what Collection opened: { ids, numbers, startIndex }
    let lastSeenId = $state(null);
    let theme = $state.raw(applyThemeTokens('system'));

    const collections = $derived(quiz ? withAllAndFlagged(quiz) : []);
    const collection = $derived(collections.find((c) => c.name === collectionName));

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
        <div class="list">
            {#each collections as item}
                <button onclick={() => openCollection(item.name)}>
                    <ProgressLabel name={item.name} ids={item.questionIds} />
                </button>
            {/each}
        </div>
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
