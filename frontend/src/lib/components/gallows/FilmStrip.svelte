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

  // Six vertical 35mm frames inside the strip.
  const FRAMES = [
    { y: 21, num: '1' },
    { y: 52, num: '2' },
    { y: 83, num: '3' },
    { y: 114, num: '4' },
    { y: 145, num: '5' },
    { y: 176, num: '6' },
  ];

  // Sprocket holes down both edges.
  const SPROCKETS_Y = [24, 39, 54, 69, 84, 99, 114, 129, 144, 159, 174, 189];

  const frameStates = $derived(
    FRAMES.map((frame, i) => ({ ...frame, scorched: i < wrongCount }))
  );
</script>

<svg
  viewBox="0 0 220 230"
  class={['artwork', { won: isWon, lost: isLost }]}
  role="img"
  aria-labelledby={titleId}
>
  <title id={titleId}>{titleText}</title>

  <!-- Subtle diagonal reel glow behind strip -->
  <ellipse cx="110" cy="112" rx="68" ry="86" class="backlight" />

  <!-- Outer film strip body -->
  <rect x="52" y="14" width="116" height="196" rx="8" class="strip-body" />

  <!-- Left and right sprocket holes -->
  {#each SPROCKETS_Y as sy}
    <rect x="59" y={sy} width="10" height="8" rx="2" class="sprocket" />
    <rect x="151" y={sy} width="10" height="8" rx="2" class="sprocket" />
  {/each}

  <!-- Six film frames -->
  {#each frameStates as frame}
    <g class={['frame', { scorched: frame.scorched, intact: !frame.scorched, won: isWon && !frame.scorched }]}>
      <rect x="76" y={frame.y} width="68" height="25" rx="3" class="frame-bg" />

      {#if frame.scorched}
        <!-- Non-color cue: jagged scorch diagonal + X tear -->
        <path
          d={`M 82 ${frame.y + 5} L 104 ${frame.y + 13} L 96 ${frame.y + 20} L 138 ${frame.y + 5}`}
          class="scorch-crack"
          fill="none"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
        <line x1="84" y1={frame.y + 19} x2="136" y2={frame.y + 6} class="scorch-slash" />
        <text x="110" y={frame.y + 16} text-anchor="middle" class="frame-tag-out">
          CUT
        </text>
      {:else}
        <!-- Intact frame with subtle corner crop marks & frame number -->
        <path
          d={`M 81 ${frame.y + 9} V ${frame.y + 4} H 86 M 139 ${frame.y + 9} V ${frame.y + 4} H 134 M 81 ${frame.y + 16} V ${frame.y + 21} H 86 M 139 ${frame.y + 16} V ${frame.y + 21} H 134`}
          class="crop-marks"
          fill="none"
        />
        <text x="110" y={frame.y + 16.5} text-anchor="middle" class="frame-num">
          F{frame.num}
        </text>
      {/if}
    </g>
  {/each}

  <!-- Bottom label bar -->
  <text x="110" y="224" text-anchor="middle" class="strip-caption">
    {#if isLost}
      REEL BURNED
    {:else if isWon}
      FINAL CUT
    {:else}
      {Math.max(0, maxWrong - wrongCount)} {Math.max(0, maxWrong - wrongCount) === 1 ? 'FRAME' : 'FRAMES'} INTACT
    {/if}
  </text>
</svg>

<style>
  .artwork {
    width: 196px;
    height: 205px;
    display: block;
  }

  .backlight {
    fill: rgba(230, 179, 90, 0.08);
    transition: fill 0.25s ease;
  }

  .artwork.won .backlight {
    fill: rgba(78, 201, 140, 0.12);
  }

  .artwork.lost .backlight {
    fill: rgba(240, 138, 132, 0.09);
  }

  .strip-body {
    fill: #1b202c;
    stroke: #687389;
    stroke-width: 2.5;
  }

  .artwork.won .strip-body {
    stroke: var(--hit);
  }

  .artwork.lost .strip-body {
    stroke: var(--miss);
  }

  .sprocket {
    fill: #0d1017;
    stroke: rgba(161, 171, 188, 0.35);
    stroke-width: 1;
  }

  .frame-bg {
    transition: fill 0.2s ease, stroke 0.2s ease;
  }

  .frame.intact .frame-bg {
    fill: rgba(230, 179, 90, 0.18);
    stroke: rgba(244, 207, 134, 0.72);
    stroke-width: 1.5;
  }

  .frame.won .frame-bg {
    fill: rgba(78, 201, 140, 0.22);
    stroke: rgba(78, 201, 140, 0.85);
    stroke-width: 1.5;
  }

  .frame.scorched .frame-bg {
    fill: #12151e;
    stroke: rgba(240, 138, 132, 0.78);
    stroke-width: 1.5;
    stroke-dasharray: 4 2.5;
  }

  .crop-marks {
    stroke: rgba(244, 207, 134, 0.65);
    stroke-width: 1.2;
  }

  .frame.won .crop-marks {
    stroke: rgba(78, 201, 140, 0.85);
  }

  .frame-num {
    font-size: 9.5px;
    font-weight: 700;
    letter-spacing: 0.08em;
    fill: var(--accent-bright);
    font-family: -apple-system, BlinkMacSystemFont, 'SF Pro Text', sans-serif;
  }

  .frame.won .frame-num {
    fill: #b6f2d4;
  }

  .scorch-crack {
    stroke: rgba(240, 138, 132, 0.38);
    stroke-width: 1.6;
  }

  .scorch-slash {
    stroke: rgba(240, 138, 132, 0.32);
    stroke-width: 1.3;
  }

  .frame-tag-out {
    font-size: 8.5px;
    font-weight: 800;
    letter-spacing: 0.14em;
    fill: var(--miss);
    font-family: -apple-system, BlinkMacSystemFont, 'SF Pro Text', sans-serif;
  }

  .strip-caption {
    font-size: 9.2px;
    font-weight: 700;
    letter-spacing: 0.1em;
    fill: var(--text-muted);
    font-family: -apple-system, BlinkMacSystemFont, 'SF Pro Text', sans-serif;
  }

  .artwork.won .strip-caption {
    fill: var(--hit);
  }

  .artwork.lost .strip-caption {
    fill: var(--miss);
  }
</style>
