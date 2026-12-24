<script>
    import Board from './board/Board.svelte';
    import Details from './Details.svelte';
    import Dice from './Dice.svelte';
    import { answers, flagged, saveAnswer, toggleFlag } from './lib/saved.js';
    import { shuffled } from './lib/session.js';

    /** A quiz passes `onnext`. Browsing leaves it out and may reveal the answer without guessing. */
    let { id, question, theme, onnext = null } = $props();

    const PROMPTS = { checker: 'Your move', double: 'Your cube decision', take: 'You are doubled' };

    // The parent remounts this component for each question, so the order is drawn once.
    // svelte-ignore state_referenced_locally
    const choices = question.kind === 'checker' ? shuffled(question.choices) : question.choices;

    let selected = $state.raw(null);
    let chosen = $state.raw(null);
    let revealed = $state(false);

    const lastCorrect = $derived(answers.get(id)); // null when done before results were saved
    const arrows = $derived(question.kind === 'checker' && selected ? selected.label : '');

    function tap(choice) {
        if (!revealed && selected === choice) {
            chosen = choice;
            saveAnswer(id, choice.correct);
            reveal();
            return;
        }
        selected = choice;
    }

    function reveal() {
        revealed = true;
        selected = choices.find((c) => c.correct && c.cost === 0) ?? selected; // show the best one
    }

    function verdict({ correct, wrongReason, label }) {
        if (correct) return 'Correct';
        if (!wrongReason) return 'Wrong';
        return label === 'No double' ? 'Right not to double, but you are too good' : 'Right not to double, but you are not too good';
    }

    function verdictClass(choice) {
        if (!revealed) return '';
        if (choice.correct) return 'right';
        return choice === chosen ? 'wrong' : '';
    }
</script>

<div class="pills">
    {#if question.decider === 'opponent'}<span class="pill">Opponent's decision</span>{/if}
    {#if answers.has(id)}
        <span class="pill" class:right={lastCorrect === true} class:wrong={lastCorrect === false}>
            {lastCorrect === false ? '✗' : '✓'} Done
        </span>
    {/if}
    <button class="flag" aria-pressed={flagged.has(id)} onclick={() => toggleFlag(id)}>
        {flagged.has(id) ? '⚑ Flagged' : '⚐ Flag'}
    </button>
</div>

<Board position={question.position} {theme} move={arrows} offered={question.kind === 'take'} />

<div class="status">
    <p class="prompt" class:right={chosen?.correct} class:wrong={chosen && !chosen.correct} role="status">
        {#if chosen}
            {verdict(chosen)}
        {:else if revealed}
            Answer
        {:else}
            {selected ? 'Tap again to confirm' : PROMPTS[question.kind]}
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
                    {#if choice.wrongReason}
                        <span class="tag">Wrong reason</span>
                    {:else}
                        <span class="cost">{choice.cost === 0 ? '0' : `−${choice.cost.toFixed(3)}`}</span>
                    {/if}
                </span>
            {/if}
        </button>
    {/each}
</div>

{#if revealed}
    {#if question.comment}
        <p class="comment">{question.comment}</p>
    {/if}
    <Details {question} choice={selected ?? choices[0]} />
{/if}

{#if chosen && onnext}
    <button class="primary next" onclick={() => onnext(chosen.correct)}>Next</button>
{/if}
