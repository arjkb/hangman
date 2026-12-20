<script lang="ts">
  interface Props {
    wrongCount: number;
    maxWrong: number;
    status: string;
  }

  let { wrongCount, maxWrong, status }: Props = $props();

  const isLost = $derived(status === 'lost');
  const isWon = $derived(status === 'won');
</script>

<div class={['figure-card', { lost: isLost, won: isWon }]}>
  <svg
    viewBox="0 0 220 230"
    class="gallows"
    role="img"
    aria-labelledby="gallows-title"
  >
    <title id="gallows-title">
      Hangman figure: {wrongCount} of {maxWrong} wrong guesses used
    </title>
    <!-- Base & Gallows -->
    <g class="frame" stroke-linecap="round" stroke-linejoin="round">
      <line x1="28" y1="208" x2="122" y2="208" />
      <line x1="58" y1="208" x2="58" y2="26" />
      <line x1="58" y1="26" x2="148" y2="26" />
      <line x1="58" y1="62" x2="94" y2="26" />
      <line x1="148" y1="26" x2="148" y2="54" />
    </g>

    <!-- 1. Head -->
    {#if wrongCount >= 1}
      <circle cx="148" cy="76" r="22" class="part" />
    {/if}

    <!-- Eyes / expression on loss -->
    {#if isLost}
      <g class="face-lost" stroke-linecap="round">
        <line x1="138" y1="69" x2="144" y2="75" />
        <line x1="144" y1="69" x2="138" y2="75" />
        <line x1="152" y1="69" x2="158" y2="75" />
        <line x1="158" y1="69" x2="152" y2="75" />
        <path d="M139 87 Q148 80 157 87" fill="none" />
      </g>
    {:else if isWon && wrongCount >= 1}
      <g class="face-won" stroke-linecap="round">
        <circle cx="141" cy="72" r="2" fill="currentColor" stroke="none" />
        <circle cx="155" cy="72" r="2" fill="currentColor" stroke="none" />
        <path d="M139 81 Q148 89 157 81" fill="none" />
      </g>
    {/if}

    <!-- 2. Torso -->
    {#if wrongCount >= 2}
      <line x1="148" y1="98" x2="148" y2="152" class="part" />
    {/if}

    <!-- 3. Left Arm -->
    {#if wrongCount >= 3}
      <line x1="148" y1="112" x2="120" y2="138" class="part" />
    {/if}

    <!-- 4. Right Arm -->
    {#if wrongCount >= 4}
      <line x1="148" y1="112" x2="176" y2="138" class="part" />
    {/if}

    <!-- 5. Left Leg -->
    {#if wrongCount >= 5}
      <line x1="148" y1="152" x2="124" y2="188" class="part" />
    {/if}

    <!-- 6. Right Leg -->
    {#if wrongCount >= 6}
      <line x1="148" y1="152" x2="172" y2="188" class="part" />
    {/if}
  </svg>

  <div class="attempts-meter">
    <div class="pips" aria-hidden="true">
      {#each Array(maxWrong) as _, i}
        <span class={['pip', { used: i < wrongCount }]}></span>
      {/each}
    </div>
    <span class="attempts-text">
      {maxWrong - wrongCount} {maxWrong - wrongCount === 1 ? 'guess' : 'guesses'} left
    </span>
  </div>
</div>

<style>
  .figure-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 12px;
    padding: 18px 20px;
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
    border-color: rgba(224, 108, 101, 0.45);
    box-shadow: 0 12px 32px rgba(224, 108, 101, 0.14);
  }

  .gallows {
    width: 196px;
    height: 205px;
  }

  .frame line {
    stroke: #667085;
    stroke-width: 5;
  }

  .part {
    fill: none;
    stroke: var(--text);
    stroke-width: 4.5;
    stroke-linecap: round;
    animation: popIn 0.2s ease-out;
  }

  .face-lost {
    stroke: var(--miss);
    stroke-width: 2.5;
  }

  .face-won {
    color: var(--hit);
    stroke: var(--hit);
    stroke-width: 2.5;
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
    box-shadow: 0 0 8px rgba(230, 179, 90, 0.35);
    transition: background-color 0.2s ease, transform 0.2s ease, box-shadow 0.2s ease;
  }

  .pip.used {
    background: var(--miss);
    box-shadow: none;
    transform: scale(0.85);
    opacity: 0.7;
  }

  .attempts-text {
    font-size: 0.8rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  @keyframes popIn {
    from {
      opacity: 0;
      transform: scale(0.92);
    }
    to {
      opacity: 1;
      transform: scale(1);
    }
  }
</style>
