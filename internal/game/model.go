package game

import (
	"math/rand"

	"hangman/internal/movie"
)

// Status represents the lifecycle of a single Hangman round.
type Status string

const (
	StatusIdle    Status = "idle"
	StatusPlaying Status = "playing"
	StatusWon     Status = "won"
	StatusLost    Status = "lost"
)

// GuessResult describes the outcome of the latest guess attempt.
type GuessResult string

const (
	GuessNone      GuessResult = ""
	GuessHit       GuessResult = "hit"
	GuessMiss      GuessResult = "miss"
	GuessDuplicate GuessResult = "duplicate"
	GuessInvalid   GuessResult = "invalid"
	GuessClue      GuessResult = "clue"
)

// TileKind classifies each character in a movie title.
type TileKind string

const (
	TileLetter TileKind = "letter"
	TileDigit  TileKind = "digit"
	TileHidden TileKind = "hidden"
	TilePunct  TileKind = "punct"
	TileSpace  TileKind = "space"
)

// Tile represents a single character slot returned to the frontend.
// While Status is playing, unrevealed guessable tiles omit Char and use
// TileHidden so neither the character nor its kind is leaked before the round concludes.
type Tile struct {
	Char        string   `json:"char"`
	Kind        TileKind `json:"kind"`
	Revealed    bool     `json:"revealed"`
	PreRevealed bool     `json:"preRevealed"`
}

// DifficultyCut controls starting hints and structural visibility per round.
type DifficultyCut string

const (
	CutMatinee   DifficultyCut = "matinee"
	CutDirectors DifficultyCut = "directors_cut"
	CutBlind     DifficultyCut = "blind_cut"
)

// GameMode controls whether attempts reset each movie or carry across an endless run.
type GameMode string

const (
	ModeStandard GameMode = "standard"
	ModeSurvival GameMode = "survival"
)

// Config controls Hangman rules.
type Config struct {
	MaxWrong       int
	RevealFraction float64
	MinHidden      int
	DifficultyCut  DifficultyCut
	GameMode       GameMode
	Rand           *rand.Rand
}

// DefaultConfig returns the standard Hangman configuration.
func DefaultConfig() Config {
	return Config{
		MaxWrong:       6,
		RevealFraction: 0.25,
		MinHidden:      3,
		DifficultyCut:  CutMatinee,
		GameMode:       ModeStandard,
	}
}

// View is the frontend-safe snapshot of the current game state.
type View struct {
	Status              Status        `json:"status"`
	DisplayTitle        []Tile        `json:"displayTitle"`
	GuessedLetters      []string      `json:"guessedLetters"`
	PreRevealedLetters  []string      `json:"preRevealedLetters"`
	CorrectLetters      []string      `json:"correctLetters"`
	WrongLetters        []string      `json:"wrongLetters"`
	WrongCount          int           `json:"wrongCount"`
	MaxWrong            int           `json:"maxWrong"`
	LastGuessResult     GuessResult   `json:"lastGuessResult"`
	LastGuess           string        `json:"lastGuess"`
	RoundNumber         int           `json:"roundNumber"`
	Wins                int           `json:"wins"`
	Losses              int           `json:"losses"`
	Skipped             int           `json:"skipped"`
	Streak              int           `json:"streak"`
	BestStreak          int           `json:"bestStreak"`
	CatalogSize         int           `json:"catalogSize"`
	RemainingInDeck     int           `json:"remainingInDeck"`
	DeckComplete        bool          `json:"deckComplete"`
	DeckReshuffled      bool          `json:"deckReshuffled"`
	DifficultyCut       DifficultyCut `json:"difficultyCut"`
	NextDifficultyCut   DifficultyCut `json:"nextDifficultyCut"`
	GameMode            GameMode      `json:"gameMode"`
	NextGameMode        GameMode      `json:"nextGameMode"`
	RoundWrongCount     int           `json:"roundWrongCount"`
	SurvivalRun         int           `json:"survivalRun"`
	BestSurvivalRun     int           `json:"bestSurvivalRun"`
	SurvivalBonusEarned bool          `json:"survivalBonusEarned"`
	CarryoverRemaining  int           `json:"carryoverRemaining"`
	Clues               []movie.Clue  `json:"clues"`
	TotalClues          int           `json:"totalClues"`
	CluesRevealed       int           `json:"cluesRevealed"`
	ClueCost            int           `json:"clueCost"`
	MinGuessesForClue   int           `json:"minGuessesForClue"`
	CanRevealClue       bool          `json:"canRevealClue"`
	NextClueType        string        `json:"nextClueType,omitempty"`
	Answer              string        `json:"answer,omitempty"`
	Year                int           `json:"year,omitempty"`
}
