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

  const BULBS = [
    { x: 64, y: 80 },
    { x: 110, y: 80 },
    { x: 156, y: 80 },
    { x: 64, y: 146 },
    { x: 110, y: 146 },
    { x: 156, y: 146 },
  ];

  const litCount = $derived(Math.max(0, maxWrong - wrongCount));
  const bulbStates = $derived(
    BULBS.map((bulb, i) => ({ ...bulb, out: i >= litCount }))
  );
</script>

<svg
  viewBox="0 0 220 230"
  class={['artwork', { won: isWon, lost: isLost }]}
  role="img"
  aria-labelledby={titleId}
>
  <title id={titleId}>{titleText}</title>

  <defs>
    <radialGradient id="bulb-glow-lit" cx="50%" cy="42%" r="55%">
      <stop offset="0%" stop-color="#fff4cc" />
      <stop offset="55%" stop-color="#f4cf86" />
      <stop offset="100%" stop-color="#d49538" />
    </radialGradient>
    <radialGradient id="bulb-glow-won" cx="50%" cy="42%" r="55%">
      <stop offset="0%" stop-color="#dcfaea" />
      <stop offset="55%" stop-color="#76dfb0" />
      <stop offset="100%" stop-color="#3ca774" />
    </radialGradient>
  </defs>

  <!-- Hanging support rods -->
  <line x1="68" y1="16" x2="68" y2="40" class="rod" />
  <line x1="152" y1="16" x2="152" y2="40" class="rod" />

  <!-- Vintage art-deco marquee frame -->
  <rect x="26" y="40" width="168" height="146" rx="16" class="sign-outer" />
  <rect x="35" y="49" width="150" height="128" rx="11" class="sign-inner" />

  <!-- Horizontal vintage trim bars -->
  <line x1="48" y1="113" x2="172" y2="113" class="trim-line" />

  <!-- Six marquee bulbs -->
  {#each bulbStates as bulb}
    <g class={['bulb', { out: bulb.out, lit: !bulb.out, won: isWon && !bulb.out }]}>
      {#if !bulb.out}
        <circle cx={bulb.x} cy={bulb.y} r="23" class="halo" />
      {/if}

      <!-- Outer bezel ring -->
      <circle cx={bulb.x} cy={bulb.y} r="17" class="socket" />

      <!-- Glass dome -->
      <circle
        cx={bulb.x}
        cy={bulb.y}
        r="13.5"
        class="glass"
        fill={bulb.out
          ? '#1a1f2b'
          : isWon
            ? 'url(#bulb-glow-won)'
            : 'url(#bulb-glow-lit)'}
      />

      {#if bulb.out}
        <!-- Non-color cue: crossed filament / cracked bulb -->
        <g class="filament-out" stroke-linecap="round">
          <line x1={bulb.x - 5} y1={bulb.y - 5} x2={bulb.x + 5} y2={bulb.y + 5} />
          <line x1={bulb.x + 5} y1={bulb.y - 5} x2={bulb.x - 5} y2={bulb.y + 5} />
        </g>
      {:else}
        <!-- Glossy highlight + warm filament arc -->
        <path
          d={`M ${bulb.x - 5} ${bulb.y + 2} Q ${bulb.x} ${bulb.y - 6} ${bulb.x + 5} ${bulb.y + 2}`}
          class="filament-lit"
          fill="none"
          stroke-linecap="round"
        />
        <circle cx={bulb.x - 4.5} cy={bulb.y - 5} r="2.2" class="specular" />
      {/if}
    </g>
  {/each}

  <!-- Base marquee placard -->
  <rect x="64" y="196" width="92" height="22" rx="6" class="placard" />
  <text x="110" y="211" text-anchor="middle" class="placard-text">
    {#if isLost}
      DARK
    {:else if isWon}
      FEATURE
    {:else}
      ON AIR · {litCount}/{maxWrong}
    {/if}
  </text>
</svg>

<style>
  .artwork {
    width: 196px;
    height: 205px;
    display: block;
  }

  .rod {
    stroke: #667085;
    stroke-width: 4;
    stroke-linecap: round;
  }

  .sign-outer {
    fill: #1b2130;
    stroke: #8a734c;
    stroke-width: 3.5;
    transition: stroke 0.25s ease;
  }

  .artwork.won .sign-outer {
    stroke: var(--hit);
  }

  .artwork.lost .sign-outer {
    stroke: var(--miss);
    stroke-dasharray: 8 5;
  }

  .sign-inner {
    fill: #111520;
    stroke: rgba(244, 207, 134, 0.3);
    stroke-width: 1.5;
  }

  .trim-line {
    stroke: rgba(161, 171, 188, 0.22);
    stroke-width: 1.5;
    stroke-dasharray: 4 4;
  }

  .halo {
    fill: rgba(244, 207, 134, 0.16);
    transition: fill 0.25s ease;
  }

  .bulb.won .halo {
    fill: rgba(78, 201, 140, 0.22);
  }

  .socket {
    fill: #242b3b;
    stroke: #6b768b;
    stroke-width: 2;
  }

  .bulb.lit .socket {
    stroke: #e6b35a;
  }

  .bulb.won .socket {
    stroke: #4ec98c;
  }

  .bulb.out .socket {
    stroke: #6c5050;
    stroke-dasharray: 3 3;
  }

  .glass {
    transition: fill 0.25s ease;
  }

  .filament-lit {
    stroke: rgba(112, 68, 12, 0.65);
    stroke-width: 1.8;
  }

  .bulb.won .filament-lit {
    stroke: rgba(20, 79, 51, 0.65);
  }

  .filament-out {
    stroke: var(--miss);
    stroke-width: 2.2;
  }

  .specular {
    fill: rgba(255, 255, 255, 0.72);
  }

  .placard {
    fill: #1b2130;
    stroke: rgba(255, 255, 255, 0.18);
    stroke-width: 1.5;
  }

  .placard-text {
    font-size: 9.5px;
    font-weight: 800;
    letter-spacing: 0.12em;
    fill: var(--accent-bright);
    font-family: -apple-system, BlinkMacSystemFont, 'SF Pro Text', sans-serif;
  }

  .artwork.won .placard-text {
    fill: var(--hit);
  }

  .artwork.lost .placard-text {
    fill: var(--miss);
  }
</style>
