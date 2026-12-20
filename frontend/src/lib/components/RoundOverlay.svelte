<script lang="ts">
  interface Props {
    status: 'won' | 'lost';
    answer: string;
    year?: number;
    streak: number;
    bestStreak: number;
    onNext: () => void;
  }

  let { status, answer, year, streak, bestStreak, onNext }: Props = $props();
</script>

<div class={['result-banner', { won: status === 'won', lost: status === 'lost' }]}>
  <div class="info">
    <p class="eyebrow-row">
      <span class="eyebrow">
        {status === 'won' ? 'Feature Complete' : 'Out of Attempts'}
      </span>
      <span class="dot" aria-hidden="true">·</span>
      <span class="outcome">
        {status === 'won' ? 'You guessed it!' : 'Better luck next reel'}
      </span>
    </p>
    <h2 class="answer">
      {answer}{#if year}&nbsp;<span class="year">({year})</span>{/if}
    </h2>
    <p class="meta">
      Streak: {streak} · Best streak: {bestStreak}
    </p>
  </div>

  <button type="button" class="next-btn" onclick={onNext}>
    Next Movie
    <span class="hint">Enter</span>
  </button>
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
