<script lang="ts">
  import { onMount } from 'svelte';

  interface Props {
    status: 'won' | 'lost';
    answer: string;
    year?: number;
    streak: number;
    bestStreak: number;
    gameMode: string;
    wrongCount: number;
    maxWrong: number;
    survivalRun: number;
    bestSurvivalRun: number;
    survivalBonusEarned: boolean;
    deckComplete?: boolean;
    remainingInDeck?: number;
    onNext: () => void;
  }

  let {
    status,
    answer,
    year,
    streak,
    bestStreak,
    gameMode,
    wrongCount,
    maxWrong,
    survivalRun,
    bestSurvivalRun,
    survivalBonusEarned,
    deckComplete = false,
    remainingInDeck = 0,
    onNext,
  }: Props = $props();

  const isSurvival = $derived(gameMode === 'survival');
  const isSurvivalGameOver = $derived(isSurvival && status === 'lost');
  const hideNextButton = $derived(isSurvivalGameOver || deckComplete);
  const survivalDeckCleared = $derived(isSurvival && status === 'won' && remainingInDeck === 0);
  const carryoverRemaining = $derived(
    Math.min(maxWrong, Math.max(0, maxWrong - wrongCount + (survivalBonusEarned ? 1 : 0)))
  );

  const eyebrow = $derived.by(() => {
    if (isSurvival) {
      return status === 'won' ? `Run: ${survivalRun} Solved` : 'Missed Movie';
    }
    return status === 'won' ? 'Feature Complete' : 'Out of Attempts';
  });

  const outcome = $derived.by(() => {
    if (isSurvival && status === 'lost') {
      return `${survivalRun} ${survivalRun === 1 ? 'movie' : 'movies'} solved`;
    }
    return status === 'won' ? 'You guessed it!' : 'Better luck next reel';
  });

  let nextBtn = $state<HTMLButtonElement | null>(null);

  onMount(() => {
    if (!hideNextButton) {
      nextBtn?.focus();
    }
  });
</script>

<div
  class={['result-banner', { won: status === 'won', lost: status === 'lost' }]}
  role="region"
  aria-label={status === 'won' ? 'Round won summary' : 'Round lost summary'}
>
  <div class="info">
    <p class="eyebrow-row">
      <span class="eyebrow">{eyebrow}</span>
      <span class="dot" aria-hidden="true">·</span>
      <span class="outcome">{outcome}</span>
    </p>
    <h2 class="answer">
      {answer}{#if year}&nbsp;<span class="year">({year})</span>{/if}
    </h2>
    <p class="meta">
      {#if isSurvival && status === 'won'}
        Carryover: {carryoverRemaining}/{maxWrong} guesses{#if survivalBonusEarned}&nbsp;<span class="bonus">(+1 flawless bonus)</span>{/if}{#if survivalDeckCleared}&nbsp;<span class="bonus">· Deck cleared — next movie reshuffles!</span>{/if}
      {:else if isSurvival && status === 'lost'}
        Best run: {bestSurvivalRun}
      {:else if deckComplete}
        Final movie of the deck
      {:else}
        Streak: {streak} · Best streak: {bestStreak}
      {/if}
    </p>
  </div>

  {#if !hideNextButton}
    <button bind:this={nextBtn} type="button" class="next-btn" onclick={onNext}>
      Next Movie
      <span class="hint">Enter</span>
    </button>
  {/if}
</div>

<style>
  .result-banner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 18px;
    padding: 16px 22px;
    border-radius: 14px;
    border: 1px solid var(--border);
    background: var(--surface);
    animation: slideUp 0.22s ease-out;
  }

  .result-banner.won {
    background: rgba(78, 201, 140, 0.1);
    border-color: rgba(78, 201, 140, 0.45);
  }

  .result-banner.lost {
    background: rgba(224, 108, 101, 0.1);
    border-color: rgba(224, 108, 101, 0.45);
  }

  .info {
    min-width: 0;
  }

  .eyebrow-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    margin: 0;
    line-height: 1.3;
  }

  .eyebrow {
    font-size: 0.7rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .won .eyebrow {
    color: var(--hit);
  }

  .lost .eyebrow {
    color: var(--miss);
  }

  .dot {
    font-size: 0.75rem;
    color: var(--text-muted);
    opacity: 0.7;
  }

  .outcome {
    font-size: 0.8rem;
    font-weight: 500;
    color: var(--text-muted);
  }

  .answer {
    margin: 5px 0 6px;
    font-size: clamp(1.35rem, 2.4vw, 1.75rem);
    font-weight: 800;
    line-height: 1.15;
    letter-spacing: -0.015em;
    color: var(--text);
    overflow-wrap: break-word;
  }

  .year {
    font-size: 0.7em;
    font-weight: 500;
    color: var(--text-muted);
  }

  .meta {
    margin: 0;
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .bonus {
    color: var(--accent-bright);
    font-weight: 600;
  }

  .next-btn {
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 11px 18px;
    border-radius: 11px;
    border: none;
    background: var(--accent);
    color: #15120c;
    font-size: 0.92rem;
    font-weight: 700;
    cursor: pointer;
    white-space: nowrap;
    transition: background-color 0.15s ease, transform 0.1s ease;
  }

  .next-btn:hover {
    background: var(--accent-bright);
    transform: translateY(-1px);
  }

  .hint {
    padding: 2px 6px;
    border-radius: 5px;
    font-size: 0.68rem;
    font-weight: 600;
    background: rgba(0, 0, 0, 0.16);
  }

  @keyframes slideUp {
    from {
      opacity: 0;
      transform: translateY(6px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
</style>
