<script lang="ts">
  interface Props {
    roundNumber: number;
    wins: number;
    losses: number;
    streak: number;
    remainingInDeck: number;
    catalogSize: number;
    gameMode: string;
    nextGameMode: string;
    survivalRun: number;
    bestSurvivalRun: number;
    onNewAction: () => void;
  }

  let {
    roundNumber,
    wins,
    losses,
    streak,
    remainingInDeck,
    catalogSize,
    gameMode,
    nextGameMode,
    survivalRun,
    bestSurvivalRun,
    onNewAction,
  }: Props = $props();

  const isSurvival = $derived(gameMode === 'survival');
  const showBestRun = $derived(isSurvival || bestSurvivalRun > 0);
  const buttonLabel = $derived(
    nextGameMode === 'survival' && isSurvival ? 'New Run' : 'New Movie'
  );
</script>

<header class="topbar">
  <div class="brand">
    <span class="badge">🎬</span>
    <div>
      <h1>Movie Hangman</h1>
      <p class="subtitle">
        {#if isSurvival}
          Survival · Deck: {remainingInDeck}/{catalogSize}
        {:else}
          Round {roundNumber} · Deck: {remainingInDeck}/{catalogSize}
        {/if}
      </p>
    </div>
  </div>

  <div class="stats">
    {#if isSurvival}
      <div class="stat">
        <span class="label">Run</span>
        <span class="value hit">{survivalRun}</span>
      </div>
      <div class="stat runs">
        <span class="label">Best Run</span>
        <span class="value accent">{bestSurvivalRun}</span>
      </div>
    {:else}
      <div class="stat">
        <span class="label">Wins</span>
        <span class="value hit">{wins}</span>
      </div>
      <div class="stat">
        <span class="label">Losses</span>
        <span class="value miss">{losses}</span>
      </div>
      <div class="stat">
        <span class="label">Streak</span>
        <span class="value accent">{streak}</span>
      </div>
      {#if showBestRun}
        <div class="stat runs">
          <span class="label">Best Run</span>
          <span class="value accent">{bestSurvivalRun}</span>
        </div>
      {/if}
    {/if}
    <button type="button" class="new-btn" onclick={onNewAction}>
      {buttonLabel}
    </button>
  </div>
</header>

<style>
  .topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 34px 28px 14px;
    --wails-draggable: drag;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .badge {
    font-size: 1.55rem;
    line-height: 1;
  }

  h1 {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--accent-bright);
  }

  .subtitle {
    margin: 2px 0 0;
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .stats {
    display: flex;
    align-items: center;
    gap: 12px;
    --wails-draggable: no-drag;
  }

  .stat {
    display: flex;
    flex-direction: column;
    align-items: center;
    min-width: 52px;
    padding: 6px 10px;
    border-radius: 10px;
    background: var(--surface);
    border: 1px solid var(--border);
  }

  .label {
    font-size: 0.65rem;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .value {
    font-size: 1.02rem;
    font-weight: 700;
  }

  .value.hit {
    color: var(--hit);
  }

  .value.miss {
    color: var(--miss);
  }

  .value.accent {
    color: var(--accent-bright);
  }

  .stat.runs {
    border-color: rgba(230, 179, 90, 0.35);
    background: rgba(230, 179, 90, 0.08);
  }

  .new-btn {
    padding: 9px 14px;
    border-radius: 10px;
    border: 1px solid rgba(230, 179, 90, 0.45);
    background: rgba(230, 179, 90, 0.12);
    color: var(--accent-bright);
    font-size: 0.85rem;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.15s ease, transform 0.1s ease;
  }

  .new-btn:hover {
    background: rgba(230, 179, 90, 0.22);
    transform: translateY(-1px);
  }
</style>
