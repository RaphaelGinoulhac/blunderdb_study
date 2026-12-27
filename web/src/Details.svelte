<script>
    /**
     * Equity and winning chances behind the answer. `choice` is the one shown on the board.
     * All numbers are the deciding player's, shown as "You" at the bottom of the board.
     */
    let { question, choice } = $props();

    const chances = $derived(question.chances ?? choice.chances);

    // The best play is the one costing nothing, even when another move is shown on the board.
    const bestPlay = $derived(question.choices.find((c) => c.correct && c.cost === 0) ?? choice);
    const equities = $derived(equitiesOf(question));

    function equitiesOf({ kind, choices, equityBefore }) {
        if (kind === 'double') return doubleEquities(choices);
        if (kind === 'checker') return [bestPlay];
        if (equityBefore === undefined) return choices; // a quiz file saved by an older version
        return [{ label: 'Before the double', equity: equityBefore }, ...choices];
    }

    /** Not doubling has one equity, shown under the name that fits: "No double" or "Too good". */
    function doubleEquities([noDouble, take, pass, tooGood]) {
        return [tooGood.equity > pass.equity ? tooGood : noDouble, take, pass];
    }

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
                {#each [['You', chances.you], ['Opponent', chances.opponent]] as [name, values]}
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
