<script lang="ts">
  interface Props {
    correctLetters: string[];
    wrongLetters: string[];
    preRevealedLetters: string[];
    disabled: boolean;
    onGuess: (key: string) => void;
  }

  let { correctLetters, wrongLetters, preRevealedLetters, disabled, onGuess }: Props = $props();

  const ROWS = [
    ['1', '2', '3', '4', '5', '6', '7', '8', '9', '0'],
    ['Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P'],
    ['A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L'],
    ['Z', 'X', 'C', 'V', 'B', 'N', 'M'],
  ];

  const correctSet = $derived(new Set(correctLetters));
  const wrongSet = $derived(new Set(wrongLetters));
  const preSet = $derived(new Set(preRevealedLetters));

  function keyState(key: string): 'hit' | 'miss' | 'pre' | 'idle' {
    if (correctSet.has(key)) return 'hit';
    if (wrongSet.has(key)) return 'miss';
    if (preSet.has(key)) return 'pre';
    return 'idle';
  }

  function keyLabel(key: string): string {
    switch (keyState(key)) {
      case 'hit':
        return `${key}, correct`;
      case 'miss':
        return `${key}, not in title`;
      case 'pre':
        return `${key}, starting hint`;
      default:
        return `Guess ${key}`;
    }
  }
</script>

<div class="keyboard" role="group" aria-label="On-screen keyboard">
  {#each ROWS as row}
    <div class="row">
      {#each row as key}
        <button
          type="button"
          class={['key', keyState(key)]}
          aria-disabled={disabled || keyState(key) !== 'idle' ? 'true' : undefined}
          onclick={() => {
            if (!disabled && keyState(key) === 'idle') onGuess(key);
          }}
          aria-label={keyLabel(key)}
        >
          {key}
          {#if keyState(key) === 'hit'}
            <span class="key-mark" aria-hidden="true">✓</span>
          {/if}
        </button>
      {/each}
    </div>
  {/each}
</div>

<style>
  .keyboard {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 14px 16px;
    border-radius: 18px;
    background: var(--surface);
    border: 1px solid var(--border);
  }

  .row {
    display: flex;
    justify-content: center;
    gap: 7px;
  }

  .key {
    position: relative;
    min-width: 44px;
    height: 44px;
    padding: 0 10px;
    border-radius: 9px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    border-bottom: 3px solid rgba(255, 255, 255, 0.22);
    background: #1d2432;
    color: var(--text);
    font-size: 0.96rem;
    font-weight: 600;
    cursor: pointer;
    transition: transform 0.1s ease, background-color 0.15s ease, border-color 0.15s ease, opacity 0.15s ease;
    user-select: none;
  }

  .key:hover:not([aria-disabled='true']) {
    background: #283146;
    border-color: rgba(230, 179, 90, 0.5);
    transform: translateY(-1px);
  }

  .key:active:not([aria-disabled='true']) {
    transform: translateY(1px);
  }

  .key.hit {
    background: rgba(78, 201, 140, 0.18);
    border-color: rgba(78, 201, 140, 0.55);
    border-bottom-color: var(--hit);
    color: var(--hit);
    cursor: default;
  }

  .key-mark {
    position: absolute;
    top: 2px;
    right: 4px;
    font-size: 0.62rem;
    font-weight: 800;
    line-height: 1;
    color: var(--hit);
  }

  .key.pre {
    background: rgba(230, 179, 90, 0.16);
    border-color: rgba(230, 179, 90, 0.5);
    border-bottom: 3px double var(--accent);
    color: var(--accent-bright);
    cursor: default;
  }

  .key.miss {
    background: rgba(240, 138, 132, 0.1);
    border-color: rgba(240, 138, 132, 0.36);
    border-bottom-color: rgba(240, 138, 132, 0.5);
    color: var(--miss);
    text-decoration: line-through;
    cursor: default;
  }

  .key[aria-disabled='true']:not(.hit):not(.pre):not(.miss) {
    opacity: 0.5;
    cursor: default;
  }
</style>
