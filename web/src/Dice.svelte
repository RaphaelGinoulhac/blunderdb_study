<script>
    let { dice } = $props();

    const PIPS = {
        1: [[50, 50]],
        2: [[28, 28], [72, 72]],
        3: [[28, 28], [50, 50], [72, 72]],
        4: [[28, 28], [72, 28], [28, 72], [72, 72]],
        5: [[28, 28], [72, 28], [50, 50], [28, 72], [72, 72]],
        6: [[28, 28], [72, 28], [28, 50], [72, 50], [28, 72], [72, 72]]
    };
</script>

{#if dice[0] > 0 && dice[1] > 0}
    <span class="dice" aria-label={`Dice ${dice[0]} and ${dice[1]}`}>
        {#each dice as die}
            <svg viewBox="0 0 100 100" width="52" height="52" aria-hidden="true">
                <rect x="4" y="4" width="92" height="92" rx="18" fill="var(--color-surface)" stroke="var(--color-text)" stroke-width="6" />
                {#each PIPS[die] as [x, y]}
                    <circle cx={x} cy={y} r="9.5" fill="var(--color-text)" />
                {/each}
            </svg>
        {/each}
    </span>
{/if}

<style>
    .dice {
        display: inline-flex;
        gap: 8px;
        vertical-align: middle;
    }
</style>
