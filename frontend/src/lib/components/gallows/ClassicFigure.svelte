<script lang="ts">
  interface Props {
    wrongCount: number;
    maxWrong: number;
    isWon: boolean;
    isLost: boolean;
    titleId: string;
    titleText: string;
  }

  let { wrongCount, isWon, isLost, titleId, titleText }: Props = $props();
</script>

<svg
  viewBox="0 0 220 230"
  class="artwork"
  role="img"
  aria-labelledby={titleId}
>
  <title id={titleId}>{titleText}</title>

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

  <!-- Expression on end states -->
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

<style>
  .artwork {
    width: 196px;
    height: 205px;
    display: block;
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
