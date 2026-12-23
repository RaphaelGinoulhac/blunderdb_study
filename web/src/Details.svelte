<script>
    /**
     * Equity and winning chances behind the answer. `choice` is the one shown on the board.
     * All numbers are the deciding player's, who sits at the bottom: `chances.you` is theirs.
     */
    let { question, choice, decider = 'you' } = $props();

    const chances = $derived(question.chances ?? choice.chances);
    const me = $derived(decider === 'you' ? 'You' : 'Opponent');
    const other = $derived(decider === 'you' ? 'Opponent' : 'You');

    // The best play is the one costing nothing, even when another move is shown on the board.
    const bestPlay = $derived(question.choices.find((c) => c.correct && c.cost === 0) ?? choice);
    // "No double" and "Too good" are the same action, so they share one equity.
    const equities = $derived(question.kind === 'checker' ? [bestPlay] : question.choices.slice(0, 3));

    function signed(equity) {
        return `${equity > 0 ? '+' : ''}${equity.toFixed(3).replace('-', '−')}`;
    }
</script>

<section>
    {#if equities[0].equity !== undefined}
        <dl>
            {#each equities as { label, equity }}
                <dt>{question.kind === 'checker' ? `Best play ${label}` : label}</dt>
                <dd>{signed(equity)}</dd>
            {/each}
        </dl>
    {/if}

    {#if chances}
        <table>
            <thead>
                <tr><th></th><th>Win</th><th>Gammon</th><th>Backg.</th></tr>
            </thead>
            <tbody>
                {#each [[me, chances.you], [other, chances.opponent]] as [name, values]}
                    <tr>
                        <th>{name}</th>
                        {#each values as value}
                            <td>{value.toFixed(1)}%</td>
                        {/each}
                    </tr>
                {/each}
            </tbody>
        </table>
    {/if}
</section>

<style>
    section {
        display: flex;
        flex-direction: column;
        gap: 10px;
        padding: 12px 14px;
        border-radius: 12px;
        background: var(--color-surface);
        font-size: 15px;
        font-variant-numeric: tabular-nums;
    }

    dl {
        display: grid;
        grid-template-columns: 1fr auto;
        gap: 4px 12px;
        margin: 0;
    }

    dd {
        margin: 0;
        text-align: right;
    }

    table {
        border-collapse: collapse;
        text-align: right;
    }

    th {
        color: var(--color-text-muted);
        font-weight: 400;
    }

    tbody th {
        text-align: left;
    }
</style>
