<script>
    import { progressText } from './lib/progress.js';
    import { answers } from './lib/saved.js';

    /** A list button's content: its name, how far along it is, and how many positions it holds. */
    let { name, ids } = $props();
</script>

<span>
    {name}
    {#if ids.length > 0}<small class="muted">{progressText(ids, answers)}</small>{/if}
</span>
<span class="muted">{ids.length}</span>

<style>
    small {
        display: block;
        font-size: 14px;
    }
</style>
