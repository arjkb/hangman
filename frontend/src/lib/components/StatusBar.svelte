<script lang="ts">
  import { tick } from 'svelte';
  import { GameMode, Status } from '../../../bindings/hangman/internal/game';

  interface Props {
    roundNumber: number;
    wins: number;
    losses: number;
    streak: number;
    remainingInDeck: number;
    catalogSize: number;
    gameMode: GameMode;
    status: Status;
    survivalRun: number;
    bestSurvivalRun: number;
    onNewAction: () => void;
    onMenu: () => void;
  }

  let {
    roundNumber,
    wins,
    losses,
    streak,
    remainingInDeck,
    catalogSize,
    gameMode,
    status,
    survivalRun,
    bestSurvivalRun,
    onNewAction,
    onMenu,
  }: Props = $props();

  let confirmingMenu = $state(false);
  let menuButton = $state<HTMLButtonElement | null>(null);
  let stayButton = $state<HTMLButtonElement | null>(null);

  const isSurvival = $derived(gameMode === GameMode.ModeSurvival);
  const showBestRun = $derived(isSurvival || bestSurvivalRun > 0);
  const buttonLabel = $derived(isSurvival ? 'New Run' : 'New Movie');
  const needsMenuConfirm = $derived(
    isSurvival && status !== Status.StatusLost && (status === Status.StatusPlaying || survivalRun > 0)
  );

  async function handleMenuClick() {
    if (needsMenuConfirm) {
      confirmingMenu = true;
      await tick();
      stayButton?.focus();
      return;
    }
    onMenu();
  }

  async function cancelLeave() {
    confirmingMenu = false;
    await tick();
    menuButton?.focus();
  }

  function confirmLeave() {
    confirmingMenu = false;
    onMenu();
  }

  function handleConfirmKeyDown(event: KeyboardEvent) {
    if (event.key === 'Escape') {
      event.preventDefault();
      void cancelLeave();
    }
  }

  $effect(() => {
    // Reset inline confirm if round ends or mode changes.
    if (!needsMenuConfirm) {
      confirmingMenu = false;
    }
  });
</script>

<header class="topbar">
  <div class="brand">
    <span class="badge" aria-hidden="true">🎬</span>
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

  <div class="stats" role="region" aria-label="Session stats and actions">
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
    {#if confirmingMenu}
      <div class="confirm-pill" role="group" aria-label="Confirm leaving survival run">
        <span>End run?</span>
        <button
          type="button"
          class="confirm-yes"
          onclick={confirmLeave}
          onkeydown={handleConfirmKeyDown}
        >
          Leave
        </button>
        <button
          bind:this={stayButton}
          type="button"
          class="confirm-no"
          onclick={cancelLeave}
          onkeydown={handleConfirmKeyDown}
        >
          Stay
        </button>
      </div>
    {:else}
      <button bind:this={menuButton} type="button" class="menu-btn" onclick={handleMenuClick}>
        Menu
      </button>
    {/if}
    <button type="button" class="new-btn" onclick={onNewAction}>
      {buttonLabel}
    </button>
  </div>
</header>

<style>
  .topbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px 16px;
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
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 12px;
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

  .menu-btn {
    padding: 9px 12px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text-muted);
    font-size: 0.84rem;
    font-weight: 600;
    cursor: pointer;
    transition: color 0.15s ease, border-color 0.15s ease;
  }

  .menu-btn:hover {
    color: var(--text);
    border-color: rgba(255, 255, 255, 0.22);
  }

  .confirm-pill {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 8px 5px 10px;
    border-radius: 10px;
    border: 1px solid rgba(224, 108, 101, 0.45);
    background: rgba(224, 108, 101, 0.12);
    font-size: 0.78rem;
    color: var(--text);
    white-space: nowrap;
  }

  .confirm-yes,
  .confirm-no {
    padding: 4px 8px;
    border-radius: 7px;
    border: none;
    font-size: 0.75rem;
    font-weight: 700;
    cursor: pointer;
  }

  .confirm-yes {
    background: var(--miss);
    color: #15120c;
  }

  .confirm-no {
    background: rgba(255, 255, 255, 0.08);
    color: var(--text-muted);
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
