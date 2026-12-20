export type GallowsTheme = 'classic' | 'marquee' | 'filmstrip' | 'clapper';

export interface GallowsThemeOption {
  id: GallowsTheme;
  label: string;
  fullName: string;
  tip: string;
}

export const GALLOWS_STORAGE_KEY = 'movie-hangman.gallows-theme';

export const GALLOWS_THEMES: GallowsThemeOption[] = [
  {
    id: 'classic',
    label: 'Figure',
    fullName: 'Classic figure',
    tip: 'Classic stick figure on the gallows',
  },
  {
    id: 'marquee',
    label: 'Marquee',
    fullName: 'Marquee bulbs',
    tip: 'Six cinema marquee bulbs burning out one by one',
  },
  {
    id: 'filmstrip',
    label: 'Film',
    fullName: 'Film strip',
    tip: 'Six 35mm film frames scorching out one by one',
  },
  {
    id: 'clapper',
    label: 'Slate',
    fullName: 'Clapperboard',
    tip: 'Clapperboard hinged arm closing down across six takes',
  },
];

export function isGallowsTheme(value: unknown): value is GallowsTheme {
  return (
    value === 'classic' ||
    value === 'marquee' ||
    value === 'filmstrip' ||
    value === 'clapper'
  );
}
