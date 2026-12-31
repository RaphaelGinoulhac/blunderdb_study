<script>
    import BlunderBanner from './BlunderBanner.svelte';
    import Board from './board/Board.svelte';
    import Details from './Details.svelte';
    import Dice from './Dice.svelte';
    import { notes, saveAnswer, saveNote } from './lib/saved.js';
    import { shuffled } from './lib/random.js';

    let { id, question, theme } = $props();

    const PROMPTS = { checker: 'Your move', double: 'Your cube decision', take: 'You are doubled' };
    const BLUNDER_COST = 0.2; // above this, a wrong answer shows the banner

    // The parent remounts this component for each question, so the order is drawn once.
    // svelte-ignore state_referenced_locally
    const choices = question.kind === 'checker' ? shuffled(question.choices) : question.choices;

    let selected = $state.raw(null);
    let chosen = $state.raw(null);
    let revealed = $state(false);
    let blundered = $state(false);

    const arrows = $derived(question.kind === 'checker' && selected ? selected.label : '');

    function tap(choice) {
        if (!revealed && selected === choice) {
            chosen = choice;
            saveAnswer(id, choice.correct);
            blundered = !choice.correct && !choice.wrongReason && choice.cost > BLUNDER_COST;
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

<div class="board-wrap">
    <Board position={question.position} {theme} move={arrows} offered={question.kind === 'take'} />
    {#if blundered}
        <BlunderBanner onend={() => (blundered = false)} />
    {/if}
</div>

<div class="status">
    <p class="prompt" class:right={chosen?.correct} class:wrong={chosen && !chosen.correct} role="status">
        {#if chosen}
            {verdict(chosen)}
        {:else if revealed}
            Answer
        {:else}
            {selected ? 'Tap to confirm' : PROMPTS[question.kind]}
        {/if}
    </p>
    {#if question.kind === 'checker'}<Dice dice={question.position.dice} />{/if}
    {#if !revealed}
        <button class="link" onclick={reveal}>Show answer</button>
    {/if}
</div>

<div class="list choices">
    {#each choices as choice}
        <button class={verdictClass(choice)} class:selected={selected === choice} onclick={() => tap(choice)}>
            <span>{choice.label}</span>
            {#if revealed}
                <span class="details">
                    {#if choice === chosen}<span class="tag">Yours</span>{/if}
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
    <textarea
        aria-label="Your note"
        placeholder="Your note: X because Y, would change if Z"
        rows="3"
        value={notes.get(id)?.text ?? ''}
        oninput={(event) => saveNote(id, event.currentTarget.value)}
    ></textarea>
    <Details {question} choice={selected ?? choices[0]} />
{/if}

<style>
    .board-wrap {
        position: relative;
    }

    textarea {
        padding: 12px 14px;
        border: 2px solid var(--color-border);
        border-radius: 12px;
        background: var(--color-surface);
        color: inherit;
        font: inherit; /* 16px or more, or iOS zooms in when typing */
        resize: vertical;
        field-sizing: content; /* grows with the text where supported */
        min-height: 92px;
    }
</style>
