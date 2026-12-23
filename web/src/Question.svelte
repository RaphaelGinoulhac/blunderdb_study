<script>
    import Board from './board/Board.svelte';
    import Details from './Details.svelte';
    import Dice from './Dice.svelte';
    import { shuffled } from './lib/session.js';

    /** A quiz passes `onnext`. Browsing leaves it out and may reveal the answer without guessing. */
    let { question, theme, onnext = null } = $props();

    // Prompt per question kind and decider ("you" or "opponent").
    const PROMPTS = {
        checker: { you: 'Your move', opponent: "Opponent's move" },
        double: { you: 'Your cube decision', opponent: "Opponent's cube decision" },
        take: { you: 'You are doubled', opponent: 'You doubled: opponent answers' }
    };

    // The parent remounts this component for each question, so the order is drawn once.
    // svelte-ignore state_referenced_locally
    const choices = question.kind === 'checker' ? shuffled(question.choices) : question.choices;

    let selected = $state.raw(null);
    let chosen = $state.raw(null);
    let revealed = $state(false);

    const arrows = $derived(question.kind === 'checker' && selected ? selected.label : '');

    function tap(choice) {
        if (!revealed && selected === choice) {
            chosen = choice;
            reveal();
            return;
        }
        selected = choice;
    }

    function reveal() {
        revealed = true;
        selected = choices.find((c) => c.correct && c.cost === 0) ?? selected; // show the best one
    }

    function verdictClass(choice) {
        if (!revealed) return '';
        if (choice.correct) return 'right';
        return choice === chosen ? 'wrong' : '';
    }
</script>

<Board position={question.position} {theme} move={arrows} offered={question.kind === 'take'} decider={question.decider} />

<div class="status">
    <p class="prompt" class:right={chosen?.correct} class:wrong={chosen && !chosen.correct} role="status">
        {#if chosen}
            {chosen.correct ? 'Correct' : 'Wrong'}
        {:else if revealed}
            Answer
        {:else}
            {selected ? 'Tap again to confirm' : PROMPTS[question.kind][question.decider]}
        {/if}
    </p>
    {#if !revealed && !onnext}
        <button class="link" onclick={reveal}>Show answer</button>
    {/if}
</div>

{#if question.kind === 'checker'}
    <div class="dice-row"><Dice dice={question.position.dice} /></div>
{/if}

<div class="list">
    {#each choices as choice}
        <button class={verdictClass(choice)} class:selected={selected === choice} onclick={() => tap(choice)}>
            <span>{choice.label}</span>
            {#if revealed}
                <span class="details">
                    {#if choice === chosen}<span class="tag">Your answer</span>{/if}
                    {#if choice.played}<span class="tag">Played</span>{/if}
                    <span class="cost">{choice.cost === 0 ? '0' : `−${choice.cost.toFixed(3)}`}</span>
                </span>
            {/if}
        </button>
    {/each}
</div>

{#if revealed}
    {#if question.comment}
        <p class="comment">{question.comment}</p>
    {/if}
    <Details {question} choice={selected ?? choices[0]} decider={question.decider} />
{/if}

{#if chosen && onnext}
    <button class="primary next" onclick={() => onnext(chosen.correct)}>Next</button>
{/if}
