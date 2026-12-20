<script lang="ts">
  import { onMount, tick } from 'svelte';
  import {
    DifficultyCut,
    GameMode,
    GuessResult,
    Status,
  } from '../bindings/hangman/internal/game';
  import {
    getState,
    guessLetter,
    returnToMenu,
    revealNextClue,
    setDifficultyCut,
    setGameMode,
    startNewGame,
    startNewRun,
    type GameView,
  } from './lib/gameApi';
  import StartScreen from './lib/components/StartScreen.svelte';
  import StatusBar from './lib/components/StatusBar.svelte';
  import HangmanFigure from './lib/components/HangmanFigure.svelte';
  import WordBoard from './lib/components/WordBoard.svelte';
  import ClueTray from './lib/components/ClueTray.svelte';
  import Keyboard from './lib/components/Keyboard.svelte';
  import RoundOverlay from './lib/components/RoundOverlay.svelte';

  const CUT_OPTIONS: { id: DifficultyCut; label: string; tip: string; description: string }[] = [
    {
      id: DifficultyCut.CutMatinee,
      label: 'Matinee',
      tip: 'Starting letter hints with punctuation and spaces shown',
      description: 'Starting hints shown; punctuation & spaces visible',
    },
    {
      id: DifficultyCut.CutDirectors,
      label: "Director's Cut",
      tip: 'No starting hints; punctuation and spaces shown',
      description: 'No starting hints; punctuation & spaces visible',
    },
    {
      id: DifficultyCut.CutBlind,
      label: 'Blind Cut',
      tip: 'No starting hints; punctuation and spaces hidden until round ends',
      description: 'No hints; punctuation & spaces hidden until solved',
    },
  ];

  const MODE_OPTIONS: { id: GameMode; label: string; tip: string; description: string }[] = [
    {
      id: GameMode.ModeStandard,
      label: 'Standard',
      tip: 'Fresh 6 wrong guesses every movie',
      description: 'Fresh 6 wrong guesses for every movie',
    },
    {
      id: GameMode.ModeSurvival,
      label: 'Survival',
      tip: 'Endless run sharing 6 wrong guesses (+1 flawless bonus)',
      description: 'Endless run on 6 shared guesses (+1 flawless bonus)',
    },
  ];

  function cutLabel(cut: DifficultyCut): string {
    return CUT_OPTIONS.find((opt) => opt.id === cut)?.label ?? 'Matinee';
  }

  function modeLabel(mode: GameMode): string {
    return MODE_OPTIONS.find((opt) => opt.id === mode)?.label ?? 'Standard';
  }

  function clueTypeLabel(type: string): string {
    switch (type) {
      case 'era':
        return 'Era';
      case 'genre':
        return 'Genre';
      case 'creative':
        return 'Director';
      case 'hook':
        return 'Plot';
      default:
        return 'Clue';
    }
  }

  let game = $state<GameView | null>(null);
  let errorMsg = $state<string>('');
  let busy = $state<boolean>(false);
  let focusedCutId = $state<DifficultyCut | null>(null);
  let playAgainBtn = $state<HTMLButtonElement | null>(null);
  let shufflePlayBtn = $state<HTMLButtonElement | null>(null);

  const isIdle = $derived(game?.status === Status.StatusIdle);
  const isPlaying = $derived(game?.status === Status.StatusPlaying);
  const isFinished = $derived(
    game?.status === Status.StatusWon || game?.status === Status.StatusLost
  );
  const isSurvivalGameOver = $derived(
    Boolean(game && game.status === Status.StatusLost && game.gameMode === GameMode.ModeSurvival)
  );
  const isDeckComplete = $derived(Boolean(game?.deckComplete));
  const winRate = $derived.by(() => {
    if (!game) return 0;
    const total = game.wins + game.losses + game.skipped;
    return total > 0 ? Math.round((game.wins / total) * 100) : 0;
  });
  const isBlindPlaying = $derived(
    isPlaying && game?.difficultyCut === DifficultyCut.CutBlind
  );
  const hasQueuedCut = $derived(
    Boolean(game && game.nextDifficultyCut !== game.difficultyCut)
  );
  const displayedCutTip = $derived.by(() => {
    const id = focusedCutId ?? game?.nextDifficultyCut;
    return CUT_OPTIONS.find((opt) => opt.id === id)?.tip ?? '';
  });

  const outcomeAnnouncement = $derived.by(() => {
    if (!game) return '';
    const titleWithYear = game.answer
      ? `${game.answer}${game.year ? ` (${game.year})` : ''}`
      : '';
    if (game.deckComplete) {
      const skippedPart = game.skipped > 0 ? `, ${game.skipped} skipped` : '';
      const header = titleWithYear ? `Round finished: ${titleWithYear}. ` : '';
      return `${header}Deck complete! ${game.wins} wins, ${game.losses} losses${skippedPart}, ${winRate}% win rate, best streak ${game.bestStreak}.`;
    }
    if (game.status === Status.StatusWon && titleWithYear) {
      return `You won! The movie is ${titleWithYear}.`;
    }
    if (game.status === Status.StatusLost && titleWithYear) {
      if (game.gameMode === GameMode.ModeSurvival) {
        return `Game over. The movie was ${titleWithYear}. You solved ${game.survivalRun} ${game.survivalRun === 1 ? 'movie' : 'movies'}. Best run: ${game.bestSurvivalRun}.`;
      }
      return `You lost. The movie was ${titleWithYear}.`;
    }
    return '';
  });

  const feedback = $derived.by(() => {
    if (!game) return { text: '', tone: 'neutral' };
    if (game.deckComplete) {
      return { text: 'Deck complete! Review your final score below.', tone: 'hit' };
    }
    if (game.status === Status.StatusWon) {
      return { text: 'Solved! Press Enter or click Next Movie.', tone: 'hit' };
    }
    if (game.status === Status.StatusLost) {
      if (game.gameMode === GameMode.ModeSurvival) {
        return { text: 'Game over. Review your run below.', tone: 'miss' };
      }
      return { text: 'Round over. The full title is revealed above.', tone: 'miss' };
    }
    switch (game.lastGuessResult) {
      case GuessResult.GuessHit:
        return { text: `Nice! "${game.lastGuess}" is in the title.`, tone: 'hit' };
      case GuessResult.GuessMiss: {
        const left = Math.max(0, game.maxWrong - game.wrongCount);
        return {
          text: `Nope — "${game.lastGuess}" isn't in the title. ${left} ${left === 1 ? 'guess' : 'guesses'} left.`,
          tone: 'miss',
        };
      }
      case GuessResult.GuessDuplicate:
        return { text: `"${game.lastGuess}" is already revealed.`, tone: 'accent' };
      case GuessResult.GuessInvalid:
        return { text: 'Guess a single letter (A–Z) or digit (0–9).', tone: 'neutral' };
      case GuessResult.GuessClue: {
        const left = Math.max(0, game.maxWrong - game.wrongCount);
        const cost = game.clueCost || 1;
        return {
          text: `${clueTypeLabel(game.lastGuess)} clue revealed (−${cost} ${cost === 1 ? 'guess' : 'guesses'}). ${left} ${left === 1 ? 'guess' : 'guesses'} left.`,
          tone: 'accent',
        };
      }
      default:
        if (game.difficultyCut === DifficultyCut.CutBlind) {
          return {
            text: 'Blind Cut — punctuation and spaces stay hidden until the round ends.',
            tone: 'neutral',
          };
        }
        if (game.difficultyCut === DifficultyCut.CutDirectors) {
          return {
            text: "Director's Cut — no starting hints. Type A–Z or 0–9 to guess.",
            tone: 'neutral',
          };
        }
        return { text: 'Amber tiles are starting hints. Type A–Z or 0–9 to guess.', tone: 'neutral' };
    }
  });

  async function run(action: () => Promise<GameView>, guard = true) {
    if (!guard || busy) return;
    busy = true;
    errorMsg = '';
    try {
      game = await action();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  const handleLoadState = () => run(getState);
  const handleNewGame = () => run(startNewGame);
  const handleNewRun = () => run(startNewRun);
  const handleGuess = (key: string) => run(() => guessLetter(key), Boolean(game && isPlaying));
  const handleSetCut = (cut: DifficultyCut) =>
    run(() => setDifficultyCut(cut), Boolean(game && game.nextDifficultyCut !== cut));
  const handleSetMode = (mode: GameMode) =>
    run(() => setGameMode(mode), Boolean(game && isIdle && game.nextGameMode !== mode));
  const handleReturnToMenu = () => run(returnToMenu, Boolean(game));
  const handleRevealClue = () =>
    run(revealNextClue, Boolean(game && isPlaying && game.canRevealClue));

  const INTERACTIVE_SELECTOR =
    'button, a, input, select, textarea, [role="button"], [role="radio"]';

  function isInteractiveTarget(target: EventTarget | null): Element | null {
    if (!(target instanceof Element)) return null;
    return target.closest(INTERACTIVE_SELECTOR);
  }

  function onKeyDown(event: KeyboardEvent) {
    if (event.metaKey || event.ctrlKey || event.altKey) return;
    if (isSurvivalGameOver || isDeckComplete) return;

    const interactive = isInteractiveTarget(event.target);
    if (event.key === 'Enter' || event.key === ' ') {
      const isStartScreenRadioEnter =
        isIdle &&
        event.key === 'Enter' &&
        interactive?.getAttribute('role') === 'radio' &&
        Boolean(interactive.closest('.start-screen'));
      if (interactive && !isStartScreenRadioEnter) return;
    }

    if (isIdle && event.key === 'Enter') {
      event.preventDefault();
      void handleNewGame();
      return;
    }
    if (isFinished && (event.key === 'Enter' || event.key === ' ')) {
      event.preventDefault();
      void handleNewGame();
      return;
    }
    if (!isPlaying) return;
    if (/^[a-zA-Z0-9]$/.test(event.key)) {
      event.preventDefault();
      void handleGuess(event.key.toUpperCase());
    }
  }

  $effect(() => {
    if (isSurvivalGameOver) {
      void tick().then(() => playAgainBtn?.focus());
    } else if (isDeckComplete) {
      void tick().then(() => shufflePlayBtn?.focus());
    }
  });

  onMount(() => {
    void handleLoadState();
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  });
</script>

<main class="shell">
  <p class="sr-only" role="status" aria-live="polite" aria-atomic="true">
    {outcomeAnnouncement}
  </p>

  {#if game && errorMsg}
    <p class="error-banner" role="alert">Something went wrong: {errorMsg}</p>
  {/if}

  {#if game && isIdle && !isDeckComplete}
    <StartScreen
      selectedCut={game.nextDifficultyCut}
      selectedMode={game.nextGameMode}
      cutOptions={CUT_OPTIONS}
      modeOptions={MODE_OPTIONS}
      catalogSize={game.catalogSize}
      {busy}
      onSelectCut={handleSetCut}
      onSelectMode={handleSetMode}
      onStart={handleNewGame}
    />
  {:else if game}
    <StatusBar
      roundNumber={game.roundNumber}
      wins={game.wins}
      losses={game.losses}
      streak={game.streak}
      remainingInDeck={game.remainingInDeck}
      catalogSize={game.catalogSize}
      gameMode={game.gameMode}
      status={game.status}
      survivalRun={game.survivalRun}
      bestSurvivalRun={game.bestSurvivalRun}
      onNewAction={handleNewRun}
      onMenu={handleReturnToMenu}
    />

    <div class="mode-strip">
      <div class="cut-control" role="group" aria-label="Difficulty cut for next movie">
        <span class="strip-label">Cut</span>
        <div class="segmented">
          {#each CUT_OPTIONS as opt}
            <button
              type="button"
              class={['seg-btn', { active: game.nextDifficultyCut === opt.id }]}
              title={opt.tip}
              aria-describedby={`cut-tip-${opt.id}`}
              aria-pressed={game.nextDifficultyCut === opt.id}
              onfocus={() => (focusedCutId = opt.id)}
              onblur={() => (focusedCutId = null)}
              onclick={() => handleSetCut(opt.id)}
            >
              {opt.label}
              <span id={`cut-tip-${opt.id}`} class="sr-only">{opt.tip}</span>
            </button>
          {/each}
        </div>
      </div>

      <div class="strip-right">
        {#if game.gameMode === GameMode.ModeSurvival && game.deckReshuffled && isPlaying}
          <span class="reshuffled-pill" role="status">
            <span aria-hidden="true">✓</span> Deck cleared — reshuffled
          </span>
        {/if}
        {#if hasQueuedCut}
          <span class="queued-note">
            Next movie: <strong>{cutLabel(game.nextDifficultyCut)}</strong>
          </span>
        {/if}
        <span class="mode-pill">
          Mode: <strong>{modeLabel(game.gameMode)}</strong>
        </span>
      </div>

      {#if displayedCutTip}
        <p class="cut-tip">{displayedCutTip}</p>
      {/if}
    </div>

    <section class="stage" aria-label="Game board">
      <HangmanFigure
        wrongCount={game.wrongCount}
        maxWrong={game.maxWrong}
        status={game.status}
      />

      <div class="play-column">
        <div class="board-card">
          <WordBoard
            tiles={game.displayTitle ?? []}
            status={game.status}
            blindMode={isBlindPlaying}
          />
          <div class="legend">
            {#if game.difficultyCut === DifficultyCut.CutMatinee}
              <span class="legend-item"><i class="swatch pre"></i>Hint</span>
            {/if}
            <span class="legend-item"><i class="swatch hit"></i>Guessed</span>
            <span class="legend-item">
              {isBlindPlaying ? 'Punctuation & spaces hidden' : 'Punctuation auto-shown'}
            </span>
          </div>
        </div>

        {#if isFinished && game.answer}
          <RoundOverlay
            status={game.status === Status.StatusWon ? 'won' : 'lost'}
            answer={game.answer}
            year={game.year}
            streak={game.streak}
            bestStreak={game.bestStreak}
            gameMode={game.gameMode}
            wrongCount={game.wrongCount}
            maxWrong={game.maxWrong}
            survivalRun={game.survivalRun}
            bestSurvivalRun={game.bestSurvivalRun}
            survivalBonusEarned={game.survivalBonusEarned}
            deckComplete={isDeckComplete}
            remainingInDeck={game.remainingInDeck}
            onNext={handleNewGame}
          />
        {:else}
          <p class="feedback {feedback.tone}" role="status" aria-live="polite">
            {feedback.text}
          </p>
        {/if}

        <ClueTray
          clues={game.clues ?? []}
          totalClues={game.totalClues}
          cluesRevealed={game.cluesRevealed}
          clueCost={game.clueCost}
          canReveal={game.canRevealClue}
          nextClueType={game.nextClueType}
          {isPlaying}
          isLost={game.status === Status.StatusLost}
          {busy}
          onReveal={handleRevealClue}
        />
      </div>
    </section>

    <section
      class="keyboard-wrap"
      aria-label={isSurvivalGameOver
        ? 'Game over summary'
        : isDeckComplete
          ? 'Deck complete summary'
          : 'Letter keyboard'}
    >
      {#if isSurvivalGameOver}
        <div class="gameover-panel" role="alert" aria-labelledby="gameover-heading">
          <div class="gameover-copy">
            <h2 id="gameover-heading" class="gameover-badge">Game Over</h2>
            <p class="gameover-summary">
              You solved <strong>{game.survivalRun}</strong>
              {game.survivalRun === 1 ? 'movie' : 'movies'} · Best run:
              <strong>{game.bestSurvivalRun}</strong>
            </p>
            <p class="gameover-note">
              Play Again starts fresh with 6 guesses and resets your current run.
            </p>
          </div>
          <div class="gameover-actions">
            <button type="button" class="gameover-menu-btn" onclick={handleReturnToMenu}>
              Change Mode
            </button>
            <button bind:this={playAgainBtn} type="button" class="play-again-btn" onclick={handleNewGame}>
              Play Again
            </button>
          </div>
        </div>
      {:else if isDeckComplete}
        <div class="deck-complete-panel" role="region" aria-labelledby="deck-complete-heading">
          <div class="gameover-copy">
            <h2 id="deck-complete-heading" class="deck-complete-badge">Deck Complete</h2>
            <p class="gameover-summary">
              {#if game.skipped > 0}
                You played <strong>{game.wins + game.losses}</strong> and skipped
                <strong>{game.skipped}</strong> of <strong>{game.catalogSize}</strong> titles.
              {:else}
                You finished all <strong>{game.catalogSize}</strong> titles.
              {/if}
            </p>
            <div class="final-stats" role="group" aria-label="Final deck scores">
              <span class="final-stat">
                <span class="final-stat-label">Wins</span>
                <strong class="final-stat-value hit">{game.wins}</strong>
              </span>
              <span class="final-stat">
                <span class="final-stat-label">Losses</span>
                <strong class="final-stat-value miss">{game.losses}</strong>
              </span>
              {#if game.skipped > 0}
                <span class="final-stat">
                  <span class="final-stat-label">Skipped</span>
                  <strong class="final-stat-value muted">{game.skipped}</strong>
                </span>
              {/if}
              <span class="final-stat">
                <span class="final-stat-label">Win Rate</span>
                <strong class="final-stat-value accent">{winRate}%</strong>
              </span>
              <span class="final-stat">
                <span class="final-stat-label">Best Streak</span>
                <strong class="final-stat-value accent">{game.bestStreak}</strong>
              </span>
            </div>
          </div>
          <div class="gameover-actions">
            <button type="button" class="gameover-menu-btn" onclick={handleReturnToMenu}>
              Change Mode
            </button>
            <button
              bind:this={shufflePlayBtn}
              type="button"
              class="play-again-btn"
              onclick={handleNewRun}
            >
              Shuffle &amp; Play Again
            </button>
          </div>
        </div>
      {:else}
        <Keyboard
          correctLetters={game.correctLetters ?? []}
          wrongLetters={game.wrongLetters ?? []}
          preRevealedLetters={game.preRevealedLetters ?? []}
          disabled={!isPlaying}
          onGuess={handleGuess}
        />
      {/if}
    </section>
  {:else if errorMsg}
    <div class="loading error" role="alert">
      <p>Could not start game: {errorMsg}</p>
      <button type="button" onclick={handleLoadState}>Retry</button>
    </div>
  {:else}
    <div class="loading">Loading movies…</div>
  {/if}
</main>

<style>
  .shell {
    display: flex;
    flex-direction: column;
    min-height: 100vh;
    width: 100%;
    max-width: 1040px;
    margin: 0 auto;
    padding-bottom: 20px;
  }

  .mode-strip {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 10px 16px;
    padding: 0 28px 6px;
    min-height: 34px;
  }

  .strip-right {
    display: inline-flex;
    align-items: center;
    gap: 12px;
  }

  .cut-control {
    display: inline-flex;
    align-items: center;
    gap: 10px;
  }

  .strip-label {
    font-size: 0.68rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .segmented {
    display: inline-flex;
    padding: 3px;
    border-radius: 10px;
    background: var(--surface);
    border: 1px solid var(--border);
    gap: 2px;
  }

  .seg-btn {
    padding: 4px 11px;
    border: none;
    border-radius: 7px;
    background: transparent;
    color: var(--text-muted);
    font-size: 0.78rem;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.15s ease, color 0.15s ease;
  }

  .seg-btn:hover {
    color: var(--text);
  }

  .seg-btn.active {
    background: rgba(230, 179, 90, 0.18);
    color: var(--accent-bright);
    box-shadow: inset 0 0 0 1px rgba(230, 179, 90, 0.42);
  }

  .queued-note {
    font-size: 0.74rem;
    color: var(--accent-bright);
    white-space: nowrap;
  }

  .reshuffled-pill {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 4px 10px;
    border-radius: 9px;
    border: 1px solid rgba(78, 201, 140, 0.5);
    background: rgba(78, 201, 140, 0.14);
    font-size: 0.74rem;
    font-weight: 600;
    color: #b6f2d4;
    white-space: nowrap;
  }

  .mode-pill {
    padding: 5px 10px;
    border-radius: 9px;
    border: 1px solid var(--border);
    background: var(--surface);
    font-size: 0.74rem;
    color: var(--text-muted);
    white-space: nowrap;
  }

  .mode-pill strong {
    color: var(--text);
    font-weight: 600;
  }

  .cut-tip {
    flex-basis: 100%;
    margin: 0;
    font-size: 0.74rem;
    color: var(--text-muted);
  }

  .stage {
    flex: 1;
    display: grid;
    grid-template-columns: 248px 1fr;
    align-items: center;
    gap: 22px;
    padding: 8px 28px 14px;
    min-height: 0;
  }

  .play-column {
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 14px;
    min-width: 0;
  }

  .board-card {
    display: flex;
    flex-direction: column;
    justify-content: center;
    border-radius: 18px;
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: 0 12px 32px rgba(0, 0, 0, 0.25);
    padding: 12px 14px 14px;
  }

  .legend {
    display: flex;
    justify-content: center;
    gap: 16px;
    font-size: 0.72rem;
    color: var(--text-muted);
    margin-top: 2px;
  }

  .legend-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .swatch {
    display: inline-block;
    width: 10px;
    height: 10px;
    border-radius: 3px;
  }

  .swatch.pre {
    background: rgba(230, 179, 90, 0.35);
    border: 1px solid var(--accent);
  }

  .swatch.hit {
    background: rgba(78, 201, 140, 0.35);
    border: 1px solid var(--hit);
  }

  .feedback {
    margin: 0;
    min-height: 22px;
    text-align: center;
    font-size: 0.9rem;
    color: var(--text-muted);
  }

  .feedback.hit {
    color: var(--hit);
  }

  .feedback.miss {
    color: var(--miss);
  }

  .feedback.accent {
    color: var(--accent-bright);
  }

  .keyboard-wrap {
    padding: 0 28px;
  }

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

  .loading {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 12px;
    color: var(--text-muted);
  }

  .loading.error {
    color: var(--miss);
  }

  .error-banner {
    margin: 12px 28px 0;
    padding: 9px 14px;
    border-radius: 10px;
    border: 1px solid rgba(240, 138, 132, 0.5);
    background: rgba(240, 138, 132, 0.12);
    color: var(--miss);
    font-size: 0.85rem;
    font-weight: 600;
    text-align: center;
  }
</style>
