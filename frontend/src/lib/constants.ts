import { DifficultyCut, GameMode } from '../../bindings/hangman/internal/game';

export interface OptionMeta<T extends string> {
  id: T;
  label: string;
  tip: string;
  description: string;
}

export const CUT_OPTIONS: OptionMeta<DifficultyCut>[] = [
  {
    id: DifficultyCut.CutMatinee,
    label: 'Matinee',
    tip: 'Starting letter hints with punctuation and spaces shown',
    description: 'Starting hints shown; punctuation & spaces visible',
  },
  {
    id: DifficultyCut.CutDirectors,
    label: "Director's Cut",
    tip: 'No starting hints; punctuation and spaces shown',
    description: 'No starting hints; punctuation & spaces visible',
  },
  {
    id: DifficultyCut.CutBlind,
    label: 'Blind Cut',
    tip: 'No starting hints; punctuation and spaces hidden until round ends',
    description: 'No hints; punctuation & spaces hidden until solved',
  },
];

export const MODE_LABELS: Record<GameMode, string> = {
  [GameMode.$zero]: 'Standard',
  [GameMode.ModeStandard]: 'Standard',
  [GameMode.ModeSurvival]: 'Survival',
};

export function buildModeOptions(maxWrong: number): OptionMeta<GameMode>[] {
  const guessNoun = maxWrong === 1 ? 'guess' : 'guesses';
  return [
    {
      id: GameMode.ModeStandard,
      label: MODE_LABELS[GameMode.ModeStandard],
      tip: `Fresh ${maxWrong} wrong ${guessNoun} every movie`,
      description: `Fresh ${maxWrong} wrong ${guessNoun} for every movie`,
    },
    {
      id: GameMode.ModeSurvival,
      label: MODE_LABELS[GameMode.ModeSurvival],
      tip: `Endless run sharing ${maxWrong} wrong ${guessNoun} (+1 flawless bonus)`,
      description: `Endless run on ${maxWrong} shared ${guessNoun} (+1 flawless bonus)`,
    },
  ];
}

export function cutLabel(cut: DifficultyCut): string {
  return CUT_OPTIONS.find((opt) => opt.id === cut)?.label ?? 'Matinee';
}

export function modeLabel(mode: GameMode): string {
  return MODE_LABELS[mode] ?? 'Standard';
}

export const CLUE_LABELS: Record<string, string> = {
  era: 'Era',
  genre: 'Genre',
  creative: 'Director',
  hook: 'Plot',
};

export function clueTypeLabel(type: string): string {
  return CLUE_LABELS[type] ?? (type ? type.charAt(0).toUpperCase() + type.slice(1) : 'Clue');
}
