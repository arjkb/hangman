<script lang="ts">
  import type { Clue } from '../../../bindings/hangman/internal/movie';

  interface Props {
    clues: Clue[];
    totalClues: number;
    cluesRevealed: number;
    clueCost: number;
    canReveal: boolean;
    nextClueType?: string;
    isPlaying: boolean;
    isLost?: boolean;
    busy: boolean;
    onReveal: () => void;
  }

  let {
    clues,
    totalClues,
    cluesRevealed,
    clueCost,
    canReveal,
    nextClueType = '',
    isPlaying,
    isLost = false,
    busy,
    onReveal,
  }: Props = $props();

  const CLUE_LABELS: Record<string, string> = {
    era: 'Era',
    genre: 'Genre',
    creative: 'Director',
    hook: 'Plot',
  };

  function labelForType(type: string): string {
    return CLUE_LABELS[type] ?? (type ? type.charAt(0).toUpperCase() + type.slice(1) : 'Next');
  }

  const allRevealed = $derived(totalClues > 0 && cluesRevealed >= totalClues);
  const hasPostLossUnviewed = $derived(isLost && clues.length > cluesRevealed);
  const displayClues = $derived(
    clues.map((clue, i) => ({ ...clue, unviewed: isLost && i >= cluesRevealed }))
  );
  const costText = $derived(`${clueCost} ${clueCost === 1 ? 'guess' : 'guesses'}`);
  const nextLabel = $derived(labelForType(nextClueType));
</script>

{#if totalClues > 0 && (isPlaying || clues.length > 0)}
  <div class="clue-tray" role="region" aria-label="Progressive clues">
    <div class="tray-header">
      <span class="tray-title">
        {#if hasPostLossUnviewed}
          Clues · {cluesRevealed}/{totalClues} used
        {:else}
          Clues · {cluesRevealed}/{totalClues}
        {/if}
      </span>

      {#if isPlaying}
        {#if allRevealed}
          <span class="tray-status">All clues revealed</span>
        {:else if canReveal}
          <button
            type="button"
            class="clue-btn"
            aria-disabled={busy ? 'true' : undefined}
            onclick={() => {
              if (!busy) onReveal();
            }}
          >
            Reveal {nextLabel} Clue (−{costText})
          </button>
        {:else}
          <span class="tray-status warn">Need 2+ guesses for clue</span>
        {/if}
      {:else if hasPostLossUnviewed}
        <span class="tray-status">Remaining clues revealed</span>
      {/if}
    </div>

    {#if clues.length > 0}
      <ol class="clue-list" aria-label={hasPostLossUnviewed ? 'Round clues including unviewed' : 'Revealed clues'}>
        {#each displayClues as clue (clue.level)}
          <li class={['clue-item', { 'post-loss': clue.unviewed }]}>
            <span class={['clue-badge', clue.type]}>{labelForType(clue.type)}</span>
            <span class="clue-text">
              {clue.text}{#if clue.unviewed}&nbsp;<span class="unviewed-tag">(unviewed)</span>{/if}
            </span>
          </li>
        {/each}
      </ol>
    {/if}
  </div>
{/if}

<style>
  .clue-tray {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 11px 16px;
    border-radius: 14px;
    background: var(--surface);
    border: 1px solid var(--border);
  }

  .tray-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 12px;
  }

  .tray-title {
    font-size: 0.7rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .tray-status {
    font-size: 0.76rem;
    font-weight: 600;
    color: var(--text-muted);
  }

  .tray-status.warn {
    color: var(--miss);
  }

  .clue-btn {
    padding: 6px 12px;
    border-radius: 9px;
    border: 1px solid rgba(230, 179, 90, 0.5);
    background: rgba(230, 179, 90, 0.14);
    color: var(--accent-bright);
    font-size: 0.78rem;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.15s ease, border-color 0.15s ease, transform 0.1s ease;
  }

  .clue-btn:hover:not([aria-disabled='true']) {
    background: rgba(230, 179, 90, 0.24);
    border-color: var(--accent-bright);
    transform: translateY(-1px);
  }

  .clue-btn[aria-disabled='true'] {
    cursor: not-allowed;
    color: var(--text-muted);
    border-color: var(--border);
    background: rgba(255, 255, 255, 0.04);
  }

  .clue-list {
    list-style: none;
    margin: 0;
    padding: 8px 0 0;
    border-top: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .clue-item {
    display: grid;
    grid-template-columns: 78px minmax(0, 1fr);
    align-items: baseline;
    gap: 12px;
    font-size: 0.84rem;
    line-height: 1.4;
    color: var(--text);
    animation: clueFade 0.18s ease-out;
  }

  .clue-item.post-loss .clue-badge {
    border-style: dashed;
  }

  .unviewed-tag {
    font-size: 0.72rem;
    font-weight: 600;
    color: var(--text-muted);
    white-space: nowrap;
  }

  .clue-badge {
    width: 100%;
    padding: 2px 7px;
    border-radius: 6px;
    border: 1px solid rgba(230, 179, 90, 0.48);
    background: rgba(230, 179, 90, 0.12);
    color: var(--accent-bright);
    font-size: 0.64rem;
    font-weight: 800;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    text-align: center;
  }

  .clue-badge.genre {
    border-color: rgba(147, 197, 253, 0.5);
    background: rgba(147, 197, 253, 0.12);
    color: #bfdbfe;
  }

  .clue-badge.creative {
    border-color: rgba(196, 181, 253, 0.5);
    background: rgba(196, 181, 253, 0.12);
    color: #ddd6fe;
  }

  .clue-badge.hook {
    border-color: rgba(78, 201, 140, 0.5);
    background: rgba(78, 201, 140, 0.12);
    color: #b6f2d4;
  }

  .clue-text {
    min-width: 0;
    overflow-wrap: break-word;
  }

  @keyframes clueFade {
    from {
      opacity: 0;
      transform: translateY(3px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
</style>
