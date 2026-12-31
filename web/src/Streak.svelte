<script>
    import { localDay, streak } from './lib/progress.js';
    import { activeDays } from './lib/saved.js';

    // Read when the first screen appears, and again when the app comes back to the front on a later day.
    let today = $state(localDay(new Date()));

    const days = $derived(streak(activeDays, today));
</script>

<svelte:document onvisibilitychange={() => (today = localDay(new Date()))} />

<p class="streak">🚀 Streak: {days.current} {days.current === 1 ? 'day' : 'days'} in a row (best {days.best})</p>

<style>
    .streak {
        color: var(--color-danger);
    }
</style>
