package service

import (
	"sync"

	"hangman/internal/game"
)

// GameService exposes Hangman actions to the Svelte frontend through Wails bindings.
type GameService struct {
	mu     sync.Mutex
	engine *game.Engine
}

// NewGameService wraps a game Engine for safe concurrent access from Wails IPC.
func NewGameService(engine *game.Engine) *GameService {
	return &GameService{engine: engine}
}

// StartNewGame begins a new round with the next movie in the shuffled deck,
// continuing an active Survival run when called after a win.
func (s *GameService) StartNewGame() (game.View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.StartNewGame()
}

// StartNewRun always starts a fresh movie with a full guess budget and resets
// any active Survival run counter.
func (s *GameService) StartNewRun() (game.View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.StartNewRun()
}

// GuessLetter submits a single A-Z or 0-9 character guess for the active round.
func (s *GameService) GuessLetter(letter string) game.View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.Guess(letter)
}

// GetState returns the current game state snapshot.
func (s *GameService) GetState() game.View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.View()
}

// SetDifficultyCut sets the difficulty cut to apply starting with the next movie.
func (s *GameService) SetDifficultyCut(cut game.DifficultyCut) (game.View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.SetDifficultyCut(cut)
}

// SetGameMode sets the game mode (Standard or endless Survival) on the start screen.
func (s *GameService) SetGameMode(mode game.GameMode) (game.View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.SetGameMode(mode)
}

// ReturnToMenu exits back to the start screen so the player can change modes.
func (s *GameService) ReturnToMenu() game.View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.ReturnToMenu()
}

// RevealNextClue reveals the next progressive clue at the cost of one wrong guess.
func (s *GameService) RevealNextClue() game.View {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.RevealNextClue()
}
