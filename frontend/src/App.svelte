<script lang="ts">
  import { onMount } from 'svelte';
  import { GuessResult, Status } from '../bindings/hangman/internal/game';
  import { guessLetter, startNewGame, type GameView } from './lib/gameApi';
  import StatusBar from './lib/components/StatusBar.svelte';
  import HangmanFigure from './lib/components/HangmanFigure.svelte';
  import WordBoard from './lib/components/WordBoard.svelte';
  import Keyboard from './lib/components/Keyboard.svelte';
  import RoundOverlay from './lib/components/RoundOverlay.svelte';

  let game = $state<GameView | null>(null);
  let errorMsg = $state<string>('');
  let busy = $state<boolean>(false);

  const isPlaying = $derived(game?.status === Status.StatusPlaying);
  const isFinished = $derived(
    game?.status === Status.StatusWon || game?.status === Status.StatusLost
  );

  const feedback = $derived.by(() => {
    if (!game) return { text: '', tone: 'neutral' };
    if (game.status === Status.StatusWon) {
      return { text: 'Solved! Press Enter or click Next Movie.', tone: 'hit' };
    }
    if (game.status === Status.StatusLost) {
      return { text: 'Round over. The full title is revealed above.', tone: 'miss' };
    }
    switch (game.lastGuessResult) {
      case GuessResult.GuessHit:
        return { text: `Nice! "${game.lastGuess}" is in the title.`, tone: 'hit' };
      case GuessResult.GuessMiss:
        return { text: `Nope — "${game.lastGuess}" isn't in the title.`, tone: 'miss' };
      case GuessResult.GuessDuplicate:
        return { text: `"${game.lastGuess}" is already revealed.`, tone: 'accent' };
      case GuessResult.GuessInvalid:
        return { text: 'Guess a single letter (A–Z) or digit (0–9).', tone: 'neutral' };
      default:
        return { text: 'Amber tiles are starting hints. Type A–Z or 0–9 to guess.', tone: 'neutral' };
    }
  });

  async function handleNewGame() {
    if (busy) return;
    busy = true;
    errorMsg = '';
    try {
      game = await startNewGame();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  async function handleGuess(key: string) {
    if (!game || !isPlaying || busy) return;
    busy = true;
    errorMsg = '';
    try {
      game = await guessLetter(key);
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  function onKeyDown(event: KeyboardEvent) {
    if (event.metaKey || event.ctrlKey || event.altKey) return;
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

  onMount(() => {
    void handleNewGame();
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  });
</script>

<main class="shell">
  {#if game}
    <StatusBar
      roundNumber={game.roundNumber}
      wins={game.wins}
      losses={game.losses}
      streak={game.streak}
      remainingInDeck={game.remainingInDeck}
      catalogSize={game.catalogSize}
      onNewMovie={handleNewGame}
    />

    <section class="stage">
      <HangmanFigure
        wrongCount={game.wrongCount}
        maxWrong={game.maxWrong}
        status={game.status}
      />

      <div class="play-column">
        <div class="board-card">
          <WordBoard tiles={game.displayTitle ?? []} status={game.status} />
          <div class="legend">
            <span class="legend-item"><i class="swatch pre"></i>Hint</span>
            <span class="legend-item"><i class="swatch hit"></i>Guessed</span>
            <span class="legend-item">Punctuation auto-shown</span>
          </div>
        </div>

        {#if isFinished && game.answer}
          <RoundOverlay
            status={game.status === Status.StatusWon ? 'won' : 'lost'}
            answer={game.answer}
            year={game.year}
            streak={game.streak}
            bestStreak={game.bestStreak}
            onNext={handleNewGame}
          />
        {:else}
          <p class="feedback {feedback.tone}" role="status" aria-live="polite">
            {feedback.text}
          </p>
        {/if}
      </div>
    </section>

    <section class="keyboard-wrap">
      <Keyboard
        correctLetters={game.correctLetters ?? []}
        wrongLetters={game.wrongLetters ?? []}
        preRevealedLetters={game.preRevealedLetters ?? []}
        disabled={!isPlaying || busy}
        onGuess={handleGuess}
      />
    </section>
  {:else if errorMsg}
    <div class="loading error">
      <p>Could not start game: {errorMsg}</p>
      <button type="button" onclick={handleNewGame}>Retry</button>
    </div>
  {:else}
    <div class="loading">Loading movies…</div>
  {/if}
</main>

<style>
  .shell {
    display: flex;
    flex-direction: column;
    height: 100%;
    max-width: 1040px;
    margin: 0 auto;
    padding-bottom: 20px;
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
</style>
