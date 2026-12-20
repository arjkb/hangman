<script lang="ts">
  import type { DifficultyCut, GameMode } from '../../../bindings/hangman/internal/game';

  interface Option<T extends string> {
    id: T;
    label: string;
    description: string;
  }

  interface Props {
    selectedCut: DifficultyCut;
    selectedMode: GameMode;
    cutOptions: Option<DifficultyCut>[];
    modeOptions: Option<GameMode>[];
    catalogSize: number;
    busy: boolean;
    onSelectCut: (cut: DifficultyCut) => void;
    onSelectMode: (mode: GameMode) => void;
    onStart: () => void;
  }

  let {
    selectedCut,
    selectedMode,
    cutOptions,
    modeOptions,
    catalogSize,
    busy,
    onSelectCut,
    onSelectMode,
    onStart,
  }: Props = $props();

  let cutButtons = $state<(HTMLButtonElement | null)[]>([]);
  let modeButtons = $state<(HTMLButtonElement | null)[]>([]);

  function handleRadioKeyDown<T extends string>(
    event: KeyboardEvent,
    options: Option<T>[],
    currentIndex: number,
    onSelect: (id: T) => void,
    refs: (HTMLButtonElement | null)[]
  ) {
    let nextIndex = -1;
    if (event.key === 'ArrowRight' || event.key === 'ArrowDown') {
      nextIndex = (currentIndex + 1) % options.length;
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') {
      nextIndex = (currentIndex - 1 + options.length) % options.length;
    } else if (event.key === 'Home') {
      nextIndex = 0;
    } else if (event.key === 'End') {
      nextIndex = options.length - 1;
    }
    if (busy || nextIndex === -1) return;
    event.preventDefault();
    onSelect(options[nextIndex].id);
    refs[nextIndex]?.focus();
  }
</script>

<section class="start-screen" aria-label="Game setup" aria-busy={busy ? 'true' : undefined}>
  <div class="hero">
    <span class="badge" aria-hidden="true">🎬</span>
    <h1>Movie Hangman</h1>
    <p class="tagline">
      Choose your difficulty cut and mode before the curtain rises · {catalogSize} titles in deck
    </p>
  </div>

  <div class="setup-card">
    <div class="group" role="radiogroup" aria-label="Difficulty cut">
      <span class="group-label">Difficulty Cut</span>
      <div class="option-grid three">
        {#each cutOptions as opt, i}
          <button
            bind:this={cutButtons[i]}
            type="button"
            role="radio"
            aria-checked={selectedCut === opt.id}
            tabindex={selectedCut === opt.id ? 0 : -1}
            class={['option-card', { active: selectedCut === opt.id }]}
            aria-disabled={busy ? 'true' : undefined}
            onclick={() => {
              if (!busy) onSelectCut(opt.id);
            }}
            onkeydown={(e) => handleRadioKeyDown(e, cutOptions, i, onSelectCut, cutButtons)}
          >
            <span class="option-title">{opt.label}</span>
            <span class="option-desc">{opt.description}</span>
          </button>
        {/each}
      </div>
    </div>

    <div class="group" role="radiogroup" aria-label="Game mode">
      <span class="group-label">Mode</span>
      <div class="option-grid two">
        {#each modeOptions as opt, i}
          <button
            bind:this={modeButtons[i]}
            type="button"
            role="radio"
            aria-checked={selectedMode === opt.id}
            tabindex={selectedMode === opt.id ? 0 : -1}
            class={['option-card', { active: selectedMode === opt.id }]}
            aria-disabled={busy ? 'true' : undefined}
            onclick={() => {
              if (!busy) onSelectMode(opt.id);
            }}
            onkeydown={(e) => handleRadioKeyDown(e, modeOptions, i, onSelectMode, modeButtons)}
          >
            <span class="option-title">{opt.label}</span>
            <span class="option-desc">{opt.description}</span>
          </button>
        {/each}
      </div>
    </div>

    <div class="actions">
      <button
        type="button"
        class="start-btn"
        aria-disabled={busy ? 'true' : undefined}
        onclick={() => {
          if (!busy) onStart();
        }}
      >
        Start Game
        <span class="hint">Enter</span>
      </button>
    </div>
  </div>
</section>

<style>
  .start-screen {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 24px;
    padding: 40px 28px 28px;
    --wails-draggable: drag;
  }

  .hero {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 6px;
  }

  .badge {
    font-size: 2.3rem;
    line-height: 1;
    margin-bottom: 2px;
  }

  h1 {
    margin: 0;
    font-size: 1.9rem;
    font-weight: 800;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--accent-bright);
  }

  .tagline {
    margin: 0;
    font-size: 0.9rem;
    color: var(--text-muted);
  }

  .setup-card {
    width: 100%;
    max-width: 720px;
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 24px;
    border-radius: 18px;
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: 0 18px 42px rgba(0, 0, 0, 0.32);
    --wails-draggable: no-drag;
  }

  .group {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .group-label {
    font-size: 0.7rem;
    font-weight: 700;
    letter-spacing: 0.09em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .option-grid {
    display: grid;
    gap: 10px;
  }

  .option-grid.three {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .option-grid.two {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .option-card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 5px;
    padding: 14px 15px;
    border-radius: 12px;
    border: 1px solid var(--border);
    background: rgba(255, 255, 255, 0.03);
    color: var(--text);
    text-align: left;
    cursor: pointer;
    transition: border-color 0.15s ease, background-color 0.15s ease, transform 0.1s ease;
  }

  .option-card:hover:not([aria-disabled='true']) {
    border-color: rgba(230, 179, 90, 0.38);
    background: rgba(255, 255, 255, 0.055);
  }

  .option-card.active {
    border-color: rgba(230, 179, 90, 0.7);
    background: rgba(230, 179, 90, 0.14);
    box-shadow: inset 0 0 0 1px rgba(230, 179, 90, 0.28);
  }

  .option-card[aria-disabled='true'] {
    opacity: 0.65;
    cursor: default;
  }

  .option-title {
    font-size: 0.96rem;
    font-weight: 700;
    color: var(--text);
  }

  .option-card.active .option-title {
    color: var(--accent-bright);
  }

  .option-desc {
    font-size: 0.78rem;
    line-height: 1.35;
    color: var(--text-muted);
  }

  .actions {
    display: flex;
    justify-content: center;
    padding-top: 4px;
  }

  .start-btn {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 13px 28px;
    border-radius: 12px;
    border: none;
    background: var(--accent);
    color: #15120c;
    font-size: 0.98rem;
    font-weight: 800;
    cursor: pointer;
    transition: background-color 0.15s ease, transform 0.1s ease;
  }

  .start-btn:hover:not([aria-disabled='true']) {
    background: var(--accent-bright);
    transform: translateY(-1px);
  }

  .start-btn[aria-disabled='true'] {
    opacity: 0.65;
    cursor: default;
  }

  .hint {
    padding: 2px 6px;
    border-radius: 5px;
    font-size: 0.68rem;
    font-weight: 600;
    background: rgba(0, 0, 0, 0.16);
  }
</style>
