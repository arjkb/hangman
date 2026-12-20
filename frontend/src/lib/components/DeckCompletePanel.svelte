<script lang="ts">
  import { onMount, tick } from 'svelte';

  interface Props {
    wins: number;
    losses: number;
    skipped: number;
    catalogSize: number;
    winRate: number;
    bestStreak: number;
    onChangeMode: () => void;
    onShufflePlayAgain: () => void;
  }

  let {
    wins,
    losses,
    skipped,
    catalogSize,
    winRate,
    bestStreak,
    onChangeMode,
    onShufflePlayAgain,
  }: Props = $props();

  let shufflePlayBtn = $state<HTMLButtonElement | null>(null);

  onMount(() => {
    void tick().then(() => shufflePlayBtn?.focus());
  });
</script>

<div class="deck-complete-panel" role="region" aria-labelledby="deck-complete-heading">
  <div class="gameover-copy">
    <h2 id="deck-complete-heading" class="deck-complete-badge">Deck Complete</h2>
    <p class="gameover-summary">
      {#if skipped > 0}
        You played <strong>{wins + losses}</strong> and skipped
        <strong>{skipped}</strong> of <strong>{catalogSize}</strong> titles.
      {:else}
        You finished all <strong>{catalogSize}</strong> titles.
      {/if}
    </p>
    <div class="final-stats" role="group" aria-label="Final deck scores">
      <span class="final-stat">
        <span class="final-stat-label">Wins</span>
        <strong class="final-stat-value hit">{wins}</strong>
      </span>
      <span class="final-stat">
        <span class="final-stat-label">Losses</span>
        <strong class="final-stat-value miss">{losses}</strong>
      </span>
      {#if skipped > 0}
        <span class="final-stat">
          <span class="final-stat-label">Skipped</span>
          <strong class="final-stat-value muted">{skipped}</strong>
        </span>
      {/if}
      <span class="final-stat">
        <span class="final-stat-label">Win Rate</span>
        <strong class="final-stat-value accent">{winRate}%</strong>
      </span>
      <span class="final-stat">
        <span class="final-stat-label">Best Streak</span>
        <strong class="final-stat-value accent">{bestStreak}</strong>
      </span>
    </div>
  </div>
  <div class="gameover-actions">
    <button type="button" class="gameover-menu-btn" onclick={onChangeMode}>
      Change Mode
    </button>
    <button
      bind:this={shufflePlayBtn}
      type="button"
      class="play-again-btn"
      onclick={onShufflePlayAgain}
    >
      Shuffle &amp; Play Again
    </button>
  </div>
</div>

<style>
  .deck-complete-panel {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 18px 22px;
    padding: 22px 26px;
    border-radius: 18px;
    background: linear-gradient(135deg, rgba(78, 201, 140, 0.16), rgba(24, 29, 41, 0.94));
    border: 1px solid rgba(78, 201, 140, 0.5);
    box-shadow: 0 14px 36px rgba(0, 0, 0, 0.32);
    animation: fadeRise 0.24s ease-out;
  }

  .gameover-copy {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .deck-complete-badge {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 900;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    color: var(--hit);
    line-height: 1.1;
  }

  .final-stats {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    margin-top: 4px;
  }

  .final-stat {
    display: inline-flex;
    align-items: baseline;
    gap: 6px;
    padding: 5px 10px;
    border-radius: 9px;
    background: rgba(15, 18, 25, 0.55);
    border: 1px solid var(--border);
  }

  .final-stat-label {
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .final-stat-value {
    font-size: 0.95rem;
    font-weight: 800;
  }

  .final-stat-value.hit {
    color: var(--hit);
  }

  .final-stat-value.miss {
    color: var(--miss);
  }

  .final-stat-value.accent {
    color: var(--accent-bright);
  }

  .final-stat-value.muted {
    color: var(--text);
  }

  .gameover-summary {
    margin: 0;
    font-size: 1rem;
    color: var(--text);
  }

  .gameover-actions {
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    gap: 10px;
  }

  .gameover-menu-btn {
    padding: 13px 18px;
    border-radius: 12px;
    border: 1px solid rgba(255, 255, 255, 0.16);
    background: rgba(255, 255, 255, 0.05);
    color: var(--text);
    font-size: 0.9rem;
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
    transition: background-color 0.15s ease, border-color 0.15s ease;
  }

  .gameover-menu-btn:hover {
    background: rgba(255, 255, 255, 0.1);
    border-color: rgba(255, 255, 255, 0.28);
  }

  .play-again-btn {
    flex-shrink: 0;
    padding: 13px 24px;
    border-radius: 12px;
    border: none;
    background: var(--accent);
    color: #15120c;
    font-size: 0.95rem;
    font-weight: 800;
    cursor: pointer;
    white-space: nowrap;
    transition: background-color 0.15s ease, transform 0.1s ease;
  }

  .play-again-btn:hover {
    background: var(--accent-bright);
    transform: translateY(-1px);
  }

  @keyframes fadeRise {
    from {
      opacity: 0;
      transform: translateY(8px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
</style>
