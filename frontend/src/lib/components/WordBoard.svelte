<script lang="ts">
  import { Status, TileKind, type Tile } from '../../../bindings/hangman/internal/game';

  interface Props {
    tiles: Tile[];
    status: Status;
    blindMode?: boolean;
  }

  let { tiles, status, blindMode = false }: Props = $props();

  const words = $derived.by(() => {
    const groups: Tile[][] = [];
    let current: Tile[] = [];
    for (const tile of tiles) {
      if (tile.kind === TileKind.TileSpace) {
        if (current.length > 0) {
          groups.push(current);
          current = [];
        }
      } else {
        current.push(tile);
      }
    }
    if (current.length > 0) {
      groups.push(current);
    }
    return groups;
  });

  const maxWordLength = $derived(words.reduce((max, word) => Math.max(max, word.length), 0));
  const isCompact = $derived(tiles.length > 26 || maxWordLength > 11);
  const isDense = $derived(tiles.length > 38 || maxWordLength > 14);

  const boardSummary = $derived.by(() => {
    if (tiles.length === 0) return 'Movie title board empty';
    if (status === Status.StatusWon || status === Status.StatusLost) {
      return `Movie title: ${tiles.map((t) => t.char).join('')}`;
    }
    if (blindMode) {
      const chars = tiles.map((t) => (t.revealed ? t.char : 'blank')).join(', ');
      return `Blind cut movie title, ${tiles.length} characters, punctuation and spaces hidden: ${chars}`;
    }
    const describedWords = words.map((word, index) => {
      const chars = word
        .map((t) => {
          if (t.kind === TileKind.TilePunct) return t.char;
          return t.revealed ? t.char : 'blank';
        })
        .join(', ');
      return `Word ${index + 1}: ${chars}`;
    });
    return `Movie title, ${words.length} ${words.length === 1 ? 'word' : 'words'}. ${describedWords.join('. ')}`;
  });
</script>

<div
  class={['board', { compact: isCompact, dense: isDense, blind: blindMode }]}
  role="group"
  aria-label={boardSummary}
>
  {#if blindMode}
    {#each tiles as tile}
      <span
        aria-hidden="true"
        class={[
          'tile',
          {
            revealed: tile.revealed && !tile.preRevealed,
            'pre-revealed': tile.preRevealed,
            'hidden-tile': !tile.revealed && status === Status.StatusPlaying,
          },
        ]}
      >
        {tile.char || '\u00a0'}
      </span>
    {/each}
  {:else}
    {#each words as word}
      <div class="word" aria-hidden="true">
        {#each word as tile}
          {#if tile.kind === TileKind.TilePunct}
            <span class="punct">{tile.char}</span>
          {:else}
            <span
              class={[
                'tile',
                {
                  revealed: tile.revealed && !tile.preRevealed,
                  'pre-revealed': tile.preRevealed,
                  missed: !tile.revealed && status === Status.StatusLost,
                  'hidden-tile': !tile.revealed && status === Status.StatusPlaying,
                },
              ]}
            >
              {tile.char || '\u00a0'}
            </span>
          {/if}
        {/each}
      </div>
    {/each}
  {/if}
</div>

<style>
  .board {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    align-items: center;
    gap: 18px 26px;
    padding: 20px 12px;
    min-height: 150px;
  }

  .board.compact {
    gap: 14px 20px;
  }

  .board.dense {
    gap: 10px 16px;
  }

  .board.blind {
    gap: 8px 6px;
    align-content: center;
  }

  .board.blind.compact {
    gap: 7px 5px;
  }

  .board.blind.dense {
    gap: 6px 4px;
  }

  .word {
    display: inline-flex;
    flex-wrap: wrap;
    justify-content: center;
    align-items: center;
    gap: 6px;
    max-width: 100%;
  }

  .compact .word {
    gap: 5px;
  }

  .dense .word {
    gap: 4px;
  }

  .tile {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 38px;
    height: 48px;
    border-radius: 9px;
    font-size: 1.45rem;
    font-weight: 600;
    letter-spacing: 0.01em;
    background: rgba(255, 255, 255, 0.04);
    border: 1px solid rgba(255, 255, 255, 0.12);
    border-bottom: 3px solid rgba(255, 255, 255, 0.25);
    color: var(--text);
    transition: transform 0.18s ease, background-color 0.2s ease, border-color 0.2s ease;
    user-select: none;
  }

  .compact .tile {
    width: 31px;
    height: 40px;
    font-size: 1.18rem;
  }

  .dense .tile {
    width: 26px;
    height: 34px;
    font-size: 1.02rem;
    border-radius: 7px;
  }

  .tile.pre-revealed {
    background: rgba(230, 179, 90, 0.14);
    border-color: rgba(230, 179, 90, 0.5);
    border-bottom: 3px double var(--accent);
    color: var(--accent-bright);
  }

  .tile.revealed {
    background: rgba(78, 201, 140, 0.12);
    border-color: rgba(78, 201, 140, 0.45);
    border-bottom: 3px solid var(--hit);
    color: var(--text);
    animation: flipIn 0.22s ease-out;
  }

  .tile.missed {
    background: rgba(240, 138, 132, 0.12);
    border-color: rgba(240, 138, 132, 0.45);
    border-bottom: 3px dashed var(--miss);
    color: var(--miss);
  }

  .punct {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 10px;
    font-size: 1.5rem;
    font-weight: 600;
    color: var(--text-muted);
    user-select: none;
  }

  .compact .punct {
    font-size: 1.25rem;
  }

  .dense .punct {
    font-size: 1.05rem;
  }

  @keyframes flipIn {
    0% {
      transform: scaleY(0.2);
      opacity: 0.4;
    }
    100% {
      transform: scaleY(1);
      opacity: 1;
    }
  }
</style>
