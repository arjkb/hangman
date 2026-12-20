import { GameService } from '../../bindings/hangman/internal/service';
import type { DifficultyCut, GameMode, View } from '../../bindings/hangman/internal/game';

export type GameView = View;

export async function startNewGame(): Promise<GameView> {
  return GameService.StartNewGame();
}

export async function startNewRun(): Promise<GameView> {
  return GameService.StartNewRun();
}

export async function guessLetter(letter: string): Promise<GameView> {
  return GameService.GuessLetter(letter);
}

export async function getState(): Promise<GameView> {
  return GameService.GetState();
}

export async function setDifficultyCut(cut: DifficultyCut): Promise<GameView> {
  return GameService.SetDifficultyCut(cut);
}

export async function setGameMode(mode: GameMode): Promise<GameView> {
  return GameService.SetGameMode(mode);
}

export async function returnToMenu(): Promise<GameView> {
  return GameService.ReturnToMenu();
}

export async function revealNextClue(): Promise<GameView> {
  return GameService.RevealNextClue();
}
