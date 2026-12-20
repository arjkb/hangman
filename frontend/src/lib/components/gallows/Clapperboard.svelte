<script lang="ts">
  interface Props {
    wrongCount: number;
    maxWrong: number;
    isWon: boolean;
    isLost: boolean;
    titleId: string;
    titleText: string;
  }

  let { wrongCount, maxWrong, isWon, isLost, titleId, titleText }: Props = $props();

  // Hinged arm angle: wide open (-24deg) at 0 wrong, snaps completely shut (0deg) at maxWrong.
  const progress = $derived(maxWrong > 0 ? Math.min(1, Math.max(0, wrongCount / maxWrong)) : 0);
  const armAngle = $derived(isLost ? 0 : -24 * (1 - progress));
  const usedBars = $derived(Math.min(maxWrong, Math.max(0, wrongCount)));

  const STRIPES = [44, 72, 100, 128, 156];
  const barStates = $derived(
    Array.from({ length: 6 }, (_, i) => ({
      bx: 40 + i * 24,
      used: i < usedBars,
    }))
  );
</script>

<svg
  viewBox="0 0 220 230"
  class={['artwork', { won: isWon, lost: isLost }]}
  role="img"
  aria-labelledby={titleId}
>
  <title id={titleId}>{titleText}</title>

  <!-- Hinged top clapper arm (rotates around bottom-left hinge at 30, 96) -->
  <g
    class="clapper-arm"
    style:transform={`rotate(${armAngle}deg)`}
    style:transform-origin="30px 96px"
  >
    <rect x="26" y="74" width="168" height="22" rx="4" class="arm-base" />
    <clipPath id="clapper-arm-clip">
      <rect x="26" y="74" width="168" height="22" rx="4" />
    </clipPath>
    <g clip-path="url(#clapper-arm-clip)">
      {#each STRIPES as sx}
        <polygon points={`${sx},74 ${sx + 14},74 ${sx + 2},96 ${sx - 12},96`} class="stripe" />
      {/each}
    </g>
    <rect x="26" y="74" width="168" height="22" rx="4" class="arm-outline" fill="none" />
  </g>

  <!-- Lower striped rail (stationary) -->
  <rect x="26" y="98" width="168" height="20" rx="3" class="rail-base" />
  <clipPath id="clapper-rail-clip">
    <rect x="26" y="98" width="168" height="20" rx="3" />
  </clipPath>
  <g clip-path="url(#clapper-rail-clip)">
    {#each STRIPES as sx}
      <polygon points={`${sx - 6},98 ${sx + 8},98 ${sx + 20},118 ${sx + 6},118`} class="stripe" />
    {/each}
  </g>
  <rect x="26" y="98" width="168" height="20" rx="3" class="arm-outline" fill="none" />

  <!-- Hinge bracket & rivet -->
  <path d="M 24 82 L 42 82 L 48 112 L 24 112 Z" class="hinge" />
  <circle cx="33" cy="97" r="4" class="rivet" />

  <!-- Main slate board -->
  <rect x="26" y="118" width="168" height="96" rx="8" class="board" />

  <!-- Chalkboard divider lines -->
  <line x1="38" y1="147" x2="182" y2="147" class="chalk-line" />
  <line x1="38" y1="184" x2="182" y2="184" class="chalk-line" />

  <!-- Slate heading -->
  <text x="110" y="137" text-anchor="middle" class="slate-heading">
    {#if isLost}
      SCENE · CUT!
    {:else if isWon}
      THAT'S A WRAP
    {:else}
      TAKE {Math.min(maxWrong, usedBars + 1)} OF {maxWrong}
    {/if}
  </text>

  <!-- Six countdown slate bars -->
  <g class="countdown-bars">
    {#each barStates as bar}
      <rect
        x={bar.bx}
        y="156"
        width="18"
        height="20"
        rx="4"
        class={['bar', { used: bar.used, intact: !bar.used, won: isWon && !bar.used }]}
      />
      {#if bar.used}
        <!-- Non-color cue: diagonal X mark inside spent bar -->
        <line x1={bar.bx + 4.5} y1="160.5" x2={bar.bx + 13.5} y2="171.5" class="bar-x" />
        <line x1={bar.bx + 13.5} y1="160.5" x2={bar.bx + 4.5} y2="171.5" class="bar-x" />
      {:else}
        <circle cx={bar.bx + 9} cy="166" r="2.6" class={isWon ? 'bar-dot won' : 'bar-dot'} />
      {/if}
    {/each}
  </g>

  <!-- Bottom slate metadata -->
  <text x="42" y="202" class="slate-meta">
    {isLost ? 'SHUTTERED' : isWon ? 'PRINT IT' : 'ROLLING'}
  </text>
  <text x="178" y="202" text-anchor="end" class="slate-meta-num">
    {Math.max(0, maxWrong - usedBars)}/{maxWrong} LEFT
  </text>
</svg>

<style>
  .artwork {
    width: 196px;
    height: 205px;
    display: block;
  }

  .clapper-arm {
    transition: transform 0.28s cubic-bezier(0.22, 1, 0.36, 1);
  }

  .arm-base,
  .rail-base {
    fill: #1b2130;
  }

  .stripe {
    fill: #ece6db;
  }

  .artwork.lost .stripe {
    fill: #f08a84;
  }

  .artwork.won .stripe {
    fill: #84dfb3;
  }

  .arm-outline {
    stroke: #6e788e;
    stroke-width: 2;
  }

  .hinge {
    fill: #2d3548;
    stroke: #7a859b;
    stroke-width: 1.5;
  }

  .rivet {
    fill: #e6b35a;
  }

  .board {
    fill: #141925;
    stroke: #6e788e;
    stroke-width: 2.2;
    transition: stroke 0.25s ease;
  }

  .artwork.won .board {
    stroke: var(--hit);
  }

  .artwork.lost .board {
    stroke: var(--miss);
    stroke-dasharray: 8 4;
  }

  .chalk-line {
    stroke: rgba(244, 239, 230, 0.2);
    stroke-width: 1.2;
  }

  .slate-heading {
    font-size: 11px;
    font-weight: 800;
    letter-spacing: 0.1em;
    fill: var(--text);
    font-family: -apple-system, BlinkMacSystemFont, 'SF Pro Text', sans-serif;
  }

  .artwork.won .slate-heading {
    fill: var(--hit);
  }

  .artwork.lost .slate-heading {
    fill: var(--miss);
  }

  .bar {
    transition: fill 0.2s ease, stroke 0.2s ease;
  }

  .bar.intact {
    fill: rgba(230, 179, 90, 0.18);
    stroke: var(--accent);
    stroke-width: 1.5;
  }

  .bar.won {
    fill: rgba(78, 201, 140, 0.22);
    stroke: var(--hit);
    stroke-width: 1.5;
  }

  .bar.used {
    fill: rgba(240, 138, 132, 0.14);
    stroke: var(--miss);
    stroke-width: 1.5;
    stroke-dasharray: 3 2;
  }

  .bar-x {
    stroke: var(--miss);
    stroke-width: 1.8;
    stroke-linecap: round;
  }

  .bar-dot {
    fill: var(--accent-bright);
  }

  .bar-dot.won {
    fill: var(--hit);
  }

  .slate-meta,
  .slate-meta-num {
    font-size: 8.8px;
    font-weight: 700;
    letter-spacing: 0.09em;
    fill: var(--text-muted);
    font-family: -apple-system, BlinkMacSystemFont, 'SF Pro Text', sans-serif;
  }

  .artwork.won .slate-meta {
    fill: var(--hit);
  }

  .artwork.lost .slate-meta {
    fill: var(--miss);
  }
</style>
