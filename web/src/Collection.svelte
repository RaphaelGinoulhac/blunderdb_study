<script>
    import { FILTERS, filterByKind } from './lib/filters.js';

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
            {@const count = filterByKind(collection.questionIds, questions, filter.kind).length}
            <button class:selected={kind === filter.kind} aria-pressed={kind === filter.kind} disabled={count === 0} onclick={() => (kind = filter.kind)}>
                <span>{filter.label}</span><span class="muted">{count}</span>
            </button>
        {/each}
    </div>

    <button class="primary" disabled={ids.length === 0} onclick={() => onquiz(ids)}>Quiz</button>
    <button class="secondary" disabled={ids.length === 0} onclick={() => onbrowse(ids)}>Browse in order</button>
</main>
