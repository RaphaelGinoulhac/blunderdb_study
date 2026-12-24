<script>
    import { FILTERS, filterByKind } from './lib/filters.js';
    import ProgressLabel from './ProgressLabel.svelte';

    let { collection, questions, onquiz, onbrowse, onback } = $props();

    let kind = $state('all');
    const ids = $derived(filterByKind(collection.questionIds, questions, kind));
</script>

<main>
    <header>
        <button class="link" onclick={onback}>Back</button>
    </header>
    <h1>{collection.name}</h1>

    <div class="list">
        {#each FILTERS as filter}
            {@const filterIds = filterByKind(collection.questionIds, questions, filter.kind)}
            <button class:selected={kind === filter.kind} aria-pressed={kind === filter.kind} disabled={filterIds.length === 0} onclick={() => (kind = filter.kind)}>
                <ProgressLabel name={filter.label} ids={filterIds} />
            </button>
        {/each}
    </div>

    <button class="primary" disabled={ids.length === 0} onclick={() => onquiz(ids)}>Quiz</button>
    <button class="secondary" disabled={ids.length === 0} onclick={() => onbrowse(ids)}>Browse in order</button>
</main>
