<script>
    import Board from './board/Board.svelte';
    import { shuffled } from './lib/session.js';

    let { question, theme, onnext } = $props();

    const PROMPTS = {
        checker: 'Your move',
        double: 'Your cube decision',
        take: 'You are doubled'
    };

    // The parent remounts this component for each question, so the order is drawn once.
    // svelte-ignore state_referenced_locally
    const choices = question.kind === 'checker' ? shuffled(question.choices) : question.choices;

    let selected = $state.raw(null);
    let chosen = $state.raw(null);

    const arrows = $derived(question.kind === 'checker' && selected ? selected.label : '');

    function tap(choice) {
        if (!chosen && selected === choice) {
            chosen = choice;
            selected = choices.find((c) => c.correct && c.cost === 0) ?? choice; // show the best one
            return;
        }
        selected = choice;
    }

    function verdictClass(choice) {
        if (!chosen) return '';
        if (choice.correct) return 'right';
        return choice === chosen ? 'wrong' : '';
    }
</script>

<Board position={question.position} {theme} move={arrows} offered={question.kind === 'take'} />

<p class="prompt" class:right={chosen?.correct} class:wrong={chosen && !chosen.correct} role="status">
    {#if chosen}
        {chosen.correct ? 'Correct' : 'Wrong'}
    {:else}
        {selected ? 'Tap again to confirm' : PROMPTS[question.kind]}
    {/if}
</p>

<div class="list">
    {#each choices as choice}
        <button class={verdictClass(choice)} class:selected={selected === choice} onclick={() => tap(choice)}>
            <span>{choice.label}</span>
            {#if chosen}
                <span class="details">
                    {#if choice === chosen}<span class="tag">Your answer</span>{/if}
                    {#if choice.played}<span class="tag">Played</span>{/if}
                    <span class="cost">{choice.cost === 0 ? '0' : `−${choice.cost.toFixed(3)}`}</span>
                </span>
            {/if}
        </button>
    {/each}
</div>

{#if chosen}
    <button class="primary next" onclick={() => onnext(chosen.correct)}>Next</button>
{/if}
