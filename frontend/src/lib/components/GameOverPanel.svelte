<script lang="ts">
  import { onMount, tick } from 'svelte';

  interface Props {
    survivalRun: number;
    bestSurvivalRun: number;
    maxWrong: number;
    onChangeMode: () => void;
    onPlayAgain: () => void;
  }

  let { survivalRun, bestSurvivalRun, maxWrong, onChangeMode, onPlayAgain }: Props = $props();

  let playAgainBtn = $state<HTMLButtonElement | null>(null);

  onMount(() => {
    void tick().then(() => playAgainBtn?.focus());
  });
</script>

<div class="gameover-panel" role="region" aria-labelledby="gameover-heading">
  <div class="gameover-copy">
    <h2 id="gameover-heading" class="gameover-badge">Game Over</h2>
    <p class="gameover-summary">
      You solved <strong>{survivalRun}</strong>
      {survivalRun === 1 ? 'movie' : 'movies'} · Best run:
      <strong>{bestSurvivalRun}</strong>
    </p>
    <p class="gameover-note">
      Play Again starts fresh with {maxWrong}
      {maxWrong === 1 ? 'guess' : 'guesses'} and resets your current run.
    </p>
  </div>
  <div class="gameover-actions">
    <button type="button" class="gameover-menu-btn" onclick={onChangeMode}>
      Change Mode
    </button>
    <button bind:this={playAgainBtn} type="button" class="play-again-btn" onclick={onPlayAgain}>
      Play Again
    </button>
  </div>
</div>

<style>
  .gameover-panel {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    padding: 24px 28px;
    border-radius: 18px;
    background: linear-gradient(135deg, rgba(224, 108, 101, 0.16), rgba(24, 29, 41, 0.94));
    border: 1px solid rgba(224, 108, 101, 0.5);
    box-shadow: 0 14px 36px rgba(0, 0, 0, 0.32);
    animation: fadeRise 0.24s ease-out;
  }

  .gameover-copy {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .gameover-badge {
    margin: 0;
    font-size: 1.55rem;
    font-weight: 900;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--miss);
    line-height: 1.1;
  }

  .gameover-summary {
    margin: 0;
    font-size: 1rem;
    color: var(--text);
  }

  .gameover-note {
    margin: 0;
    font-size: 0.8rem;
    color: var(--text-muted);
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
