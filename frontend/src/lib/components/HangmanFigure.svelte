<script lang="ts">
  import { Status } from '../../../bindings/hangman/internal/game';
  import {
    GALLOWS_STORAGE_KEY,
    GALLOWS_THEMES,
    isGallowsTheme,
    type GallowsTheme,
  } from './gallows/types';
  import ClassicFigure from './gallows/ClassicFigure.svelte';
  import MarqueeBulbs from './gallows/MarqueeBulbs.svelte';
  import FilmStrip from './gallows/FilmStrip.svelte';
  import Clapperboard from './gallows/Clapperboard.svelte';

  interface Props {
    wrongCount: number;
    maxWrong: number;
    status: Status;
  }

  let { wrongCount, maxWrong, status }: Props = $props();

  function loadInitialTheme(): GallowsTheme {
    try {
      const saved = window.localStorage.getItem(GALLOWS_STORAGE_KEY);
      if (isGallowsTheme(saved)) return saved;
    } catch {
      // Ignore storage errors (e.g., restricted context).
    }
    return 'classic';
  }

  let theme = $state<GallowsTheme>(loadInitialTheme());
  let themeButtons = $state<(HTMLButtonElement | null)[]>([]);

  const isLost = $derived(status === Status.StatusLost);
  const isWon = $derived(status === Status.StatusWon);
  const remaining = $derived(Math.max(0, maxWrong - wrongCount));
  const activeOption = $derived(
    GALLOWS_THEMES.find((opt) => opt.id === theme) ?? GALLOWS_THEMES[0]
  );

  const titleId = 'gallows-title';
  const titleText = $derived.by(() => {
    const noun = remaining === 1 ? 'guess' : 'guesses';
    return `${activeOption.fullName}: ${wrongCount} of ${maxWrong} wrong guesses used, ${remaining} ${noun} left`;
  });

  function selectTheme(next: GallowsTheme) {
    theme = next;
    try {
      window.localStorage.setItem(GALLOWS_STORAGE_KEY, next);
    } catch {
      // Ignore storage errors.
    }
  }

  function handleThemeKeyDown(event: KeyboardEvent, index: number) {
    let nextIndex = -1;
    if (event.key === 'ArrowRight' || event.key === 'ArrowDown') {
      nextIndex = (index + 1) % GALLOWS_THEMES.length;
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') {
      nextIndex = (index - 1 + GALLOWS_THEMES.length) % GALLOWS_THEMES.length;
    } else if (event.key === 'Home') {
      nextIndex = 0;
    } else if (event.key === 'End') {
      nextIndex = GALLOWS_THEMES.length - 1;
    }
    if (nextIndex === -1) return;
    event.preventDefault();
    selectTheme(GALLOWS_THEMES[nextIndex].id);
    themeButtons[nextIndex]?.focus();
  }
</script>

<div class={['figure-card', { lost: isLost, won: isWon }]}>
  <div class="artwork-slot">
    {#if theme === 'marquee'}
      <MarqueeBulbs {wrongCount} {maxWrong} {isWon} {isLost} {titleId} {titleText} />
    {:else if theme === 'filmstrip'}
      <FilmStrip {wrongCount} {maxWrong} {isWon} {isLost} {titleId} {titleText} />
    {:else if theme === 'clapper'}
      <Clapperboard {wrongCount} {maxWrong} {isWon} {isLost} {titleId} {titleText} />
    {:else}
      <ClassicFigure {wrongCount} {maxWrong} {isWon} {isLost} {titleId} {titleText} />
    {/if}
  </div>

  <div class="attempts-meter">
    <div class="pips" aria-hidden="true">
      {#each Array(maxWrong) as _, i}
        <span class={['pip', { used: i < wrongCount }]}></span>
      {/each}
    </div>
    <span class="attempts-text">
      {remaining} {remaining === 1 ? 'guess' : 'guesses'} left
    </span>
  </div>

  <div class="theme-picker" role="radiogroup" aria-label="Gallows style">
    {#each GALLOWS_THEMES as opt, i}
      <button
        bind:this={themeButtons[i]}
        type="button"
        role="radio"
        aria-checked={theme === opt.id}
        aria-label={opt.fullName}
        aria-describedby={`gallows-tip-${opt.id}`}
        title={opt.tip}
        tabindex={theme === opt.id ? 0 : -1}
        class={['theme-btn', { active: theme === opt.id }]}
        onclick={() => selectTheme(opt.id)}
        onkeydown={(e) => handleThemeKeyDown(e, i)}
      >
        {opt.label}
        <span id={`gallows-tip-${opt.id}`} class="sr-only">{opt.tip}</span>
      </button>
    {/each}
  </div>
  <p class="theme-tip">{activeOption.tip}</p>
</div>

<style>
  .figure-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 12px;
    padding: 16px 16px 14px;
    border-radius: 18px;
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: 0 12px 32px rgba(0, 0, 0, 0.28);
    transition: border-color 0.25s ease, box-shadow 0.25s ease;
  }

  .figure-card.won {
    border-color: rgba(78, 201, 140, 0.45);
    box-shadow: 0 12px 32px rgba(78, 201, 140, 0.12);
  }

  .figure-card.lost {
    border-color: rgba(240, 138, 132, 0.48);
    box-shadow: 0 12px 32px rgba(240, 138, 132, 0.14);
  }

  .artwork-slot {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 196px;
    height: 205px;
  }

  .attempts-meter {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
  }

  .pips {
    display: flex;
    gap: 7px;
  }

  .pip {
    width: 11px;
    height: 11px;
    border-radius: 999px;
    background: var(--accent);
    border: 1.5px solid var(--accent-bright);
    box-shadow: 0 0 8px rgba(230, 179, 90, 0.35);
    transition: background-color 0.2s ease, border-color 0.2s ease, transform 0.2s ease,
      box-shadow 0.2s ease;
  }

  .pip.used {
    background: transparent;
    border: 1.5px dashed var(--miss);
    box-shadow: none;
    transform: scale(0.9);
  }

  .attempts-text {
    font-size: 0.8rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .theme-picker {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 5px;
    width: 100%;
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }

  .theme-btn {
    padding: 5px 8px;
    border-radius: 8px;
    border: 1px solid rgba(255, 255, 255, 0.1);
    background: rgba(255, 255, 255, 0.03);
    color: var(--text-muted);
    font-size: 0.74rem;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
  }

  .theme-btn:hover {
    color: var(--text);
    background: rgba(255, 255, 255, 0.07);
    border-color: rgba(255, 255, 255, 0.2);
  }

  .theme-btn.active {
    background: rgba(230, 179, 90, 0.18);
    color: var(--accent-bright);
    border-color: rgba(230, 179, 90, 0.55);
  }

  .theme-tip {
    margin: -4px 0 0;
    font-size: 0.7rem;
    line-height: 1.3;
    text-align: center;
    color: var(--text-muted);
  }

  @media (max-width: 860px) {
    .figure-card {
      display: grid;
      grid-template-columns: auto minmax(160px, 1fr);
      grid-template-areas:
        'art meter'
        'art picker'
        'art tip';
      align-items: center;
      gap: 8px 18px;
      padding: 12px 18px;
    }

    .artwork-slot {
      grid-area: art;
      width: 142px;
      height: 148px;
    }

    .attempts-meter {
      grid-area: meter;
      align-self: end;
    }

    .theme-picker {
      grid-area: picker;
      padding-top: 0;
      border-top: none;
    }

    .theme-tip {
      grid-area: tip;
      align-self: start;
      margin: 0;
    }
  }
</style>
