<script>
    import { FILTERS, filterByKind } from './lib/filters.js';
    import { randomIndex } from './lib/random.js';
    import { answers } from './lib/saved.js';
    import PositionMap from './PositionMap.svelte';
    import ProgressLabel from './ProgressLabel.svelte';

    let { collection, questions, kind = $bindable(), lastSeenId, onbrowse, onback } = $props();

    const ids = $derived(filterByKind(collection.questionIds, questions, kind));
    // Numbered within the collection, so a position keeps its number whatever the filter.
    const numbers = $derived(new Map(collection.questionIds.map((id, i) => [id, i + 1])));

    function open(index) {
        onbrowse({ ids, numbers, startIndex: index });
    }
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

    <button class="primary" disabled={ids.length === 0} onclick={() => open(randomIndex(ids, answers))}>Random position</button>
    <PositionMap {ids} {numbers} {lastSeenId} onpick={open} />
</main>
