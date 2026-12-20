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

// StartNewGame begins a new round with the next movie in the shuffled deck.
func (s *GameService) StartNewGame() (game.View, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.StartNewGame()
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
