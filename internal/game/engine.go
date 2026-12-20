package game

import (
	"errors"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"hangman/internal/movie"
)

const defaultClueCost = 1

var (
	ErrNoMovies             = errors.New("movie repository contains no movies")
	ErrInvalidDifficultyCut = errors.New("invalid difficulty cut")
	ErrInvalidGameMode      = errors.New("invalid game mode")
	ErrModeLockedDuringGame = errors.New("cannot change game mode while a game is in progress")
)

// Engine manages pure Hangman game state without any UI or Wails dependencies.
type Engine struct {
	cfg Config
	rng *rand.Rand

	movies              []movie.Movie
	deck                []int
	deckPos             int
	deckComplete        bool
	deckFinishedPending bool
	deckReshuffled      bool

	roundCut       DifficultyCut
	nextCut        DifficultyCut
	roundMode      GameMode
	nextMode       GameMode
	lastPlayedMode GameMode

	current           movie.Movie
	roundClues        []movie.Clue
	revealedClueCount int
	targetChars       map[rune]bool
	preRevealed       map[rune]bool
	guessed           map[rune]bool

	status          Status
	wrongCount      int
	roundWrongCount int
	lastResult      GuessResult
	lastGuess       string

	survivalRun         int
	bestSurvivalRun     int
	survivalBonusEarned bool

	roundNumber int
	wins        int
	losses      int
	skipped     int
	streak      int
	bestStreak  int
}

// NewEngine creates a new Hangman engine backed by repo.
func NewEngine(repo movie.Repository, cfg Config) (*Engine, error) {
	if repo == nil || repo.Count() == 0 {
		return nil, ErrNoMovies
	}

	defaults := DefaultConfig()
	if cfg.MaxWrong <= 0 {
		cfg.MaxWrong = defaults.MaxWrong
	}
	if cfg.RevealFraction < 0 || cfg.RevealFraction >= 1 {
		cfg.RevealFraction = defaults.RevealFraction
	}
	if cfg.MinHidden <= 0 {
		cfg.MinHidden = defaults.MinHidden
	}
	if cfg.DifficultyCut == "" {
		cfg.DifficultyCut = defaults.DifficultyCut
	} else if !isValidDifficultyCut(cfg.DifficultyCut) {
		return nil, ErrInvalidDifficultyCut
	}
	if cfg.GameMode == "" {
		cfg.GameMode = defaults.GameMode
	} else if !isValidGameMode(cfg.GameMode) {
		return nil, ErrInvalidGameMode
	}

	rng := cfg.Rand
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	movies := repo.List()
	deck := make([]int, len(movies))
	for i := range deck {
		deck[i] = i
	}
	rng.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})

	return &Engine{
		cfg:         cfg,
		rng:         rng,
		movies:      movies,
		deck:        deck,
		roundCut:    cfg.DifficultyCut,
		nextCut:     cfg.DifficultyCut,
		roundMode:   cfg.GameMode,
		nextMode:    cfg.GameMode,
		status:      StatusIdle,
		targetChars: make(map[rune]bool),
		preRevealed: make(map[rune]bool),
		guessed:     make(map[rune]bool),
	}, nil
}

// SetDifficultyCut queues the difficulty cut for the next movie without
// interrupting or forfeiting the active round.
func (e *Engine) SetDifficultyCut(cut DifficultyCut) (View, error) {
	if !isValidDifficultyCut(cut) {
		return View{}, ErrInvalidDifficultyCut
	}
	e.nextCut = cut
	return e.View(), nil
}

// SetGameMode sets the game mode (Standard or endless Survival) while on the
// start screen. Once a game is underway, return to the menu to switch modes.
func (e *Engine) SetGameMode(mode GameMode) (View, error) {
	if !isValidGameMode(mode) {
		return View{}, ErrInvalidGameMode
	}
	if e.status != StatusIdle {
		return View{}, ErrModeLockedDuringGame
	}
	e.nextMode = mode
	e.roundMode = mode
	return e.View(), nil
}

// ReturnToMenu exits the active round/run back to the idle setup screen.
// If the player resumes the same mode, Standard keeps its deck and stats;
// switching to a different mode starts fresh with a newly shuffled deck.
// bestSurvivalRun is always preserved as the session high score.
func (e *Engine) ReturnToMenu() View {
	if e.status == StatusPlaying && e.roundMode == ModeStandard {
		e.skipped++
		e.streak = 0
		if len(e.deck) > 0 && e.deckPos >= len(e.deck) {
			e.deckFinishedPending = true
		}
	}
	e.status = StatusIdle
	e.clearRoundState()
	e.survivalRun = 0
	e.survivalBonusEarned = false
	e.deckComplete = false
	e.roundMode = e.nextMode
	e.roundCut = e.nextCut
	return e.View()
}

type startTransition int

const (
	transitionModeSwitch startTransition = iota
	transitionDeckFinished
	transitionStandardReshuffle
	transitionStandardSkip
	transitionStandardNext
	transitionContinueSurvival
	transitionFreshSurvivalRun
)

func (e *Engine) classifyStartTransition(allowContinue bool) startTransition {
	prevMode := e.lastPlayedMode
	prevStatus := e.status
	if prevMode != "" && prevMode != e.nextMode {
		return transitionModeSwitch
	}

	deckExhausted := len(e.deck) > 0 && e.deckPos >= len(e.deck)
	if e.nextMode == ModeStandard {
		if deckExhausted {
			if (prevStatus == StatusPlaying && prevMode == ModeStandard) || e.deckFinishedPending {
				return transitionDeckFinished
			}
			return transitionStandardReshuffle
		}
		if prevStatus == StatusPlaying && prevMode == ModeStandard {
			return transitionStandardSkip
		}
		return transitionStandardNext
	}

	if allowContinue && prevMode == ModeSurvival && prevStatus == StatusWon {
		return transitionContinueSurvival
	}
	return transitionFreshSurvivalRun
}

// StartNewGame selects the next unseen movie (reshuffling when the deck ends),
// applies any queued cut/mode, and continues an active Survival run after a win.
func (e *Engine) StartNewGame() (View, error) {
	return e.startMovie(true)
}

// StartNewRun always starts a fresh movie with a full wrong-guess budget and
// resets any active Survival run counter (even when called from a win screen).
func (e *Engine) StartNewRun() (View, error) {
	return e.startMovie(false)
}

func (e *Engine) startMovie(allowContinue bool) (View, error) {
	if len(e.movies) == 0 {
		return View{}, ErrNoMovies
	}

	prevMode := e.lastPlayedMode
	prevStatus := e.status
	transition := e.classifyStartTransition(allowContinue)
	reshuffled := false

	switch transition {
	case transitionDeckFinished:
		if prevStatus == StatusPlaying && prevMode == ModeStandard {
			e.skipped++
			e.streak = 0
		}
		e.clearRoundState()
		e.status = StatusIdle
		e.deckFinishedPending = false
		e.deckComplete = true
		return e.View(), nil

	case transitionModeSwitch, transitionStandardReshuffle:
		e.reshuffleDeck()
		reshuffled = true
		e.resetSessionStats()
		e.wrongCount = 0
		e.survivalRun = 0

	case transitionStandardSkip:
		e.skipped++
		e.streak = 0
		e.wrongCount = 0
		e.survivalRun = 0

	case transitionStandardNext:
		e.wrongCount = 0
		e.survivalRun = 0

	case transitionContinueSurvival:
		if e.deckPos >= len(e.deck) {
			e.reshuffleDeck()
			reshuffled = true
		}
		if e.survivalBonusEarned && e.wrongCount > 0 {
			e.wrongCount--
		}

	case transitionFreshSurvivalRun:
		if e.deckPos >= len(e.deck) {
			e.reshuffleDeck()
			reshuffled = true
		}
		e.wrongCount = 0
		e.survivalRun = 0
		if prevMode == ModeSurvival && (prevStatus == StatusLost || prevStatus == StatusIdle || !allowContinue) {
			e.resetSessionStats()
		}
	}

	e.dealNextMovie(transition == transitionContinueSurvival && reshuffled)
	return e.View(), nil
}

func (e *Engine) clearRoundState() {
	e.current = movie.Movie{}
	e.roundClues = nil
	e.revealedClueCount = 0
	e.targetChars = make(map[rune]bool)
	e.preRevealed = make(map[rune]bool)
	e.guessed = make(map[rune]bool)
	e.wrongCount = 0
	e.roundWrongCount = 0
	e.lastResult = GuessNone
	e.lastGuess = ""
	e.deckReshuffled = false
}

func (e *Engine) reshuffleDeck() {
	hasAvoid := e.deckPos > 0 && e.deckPos <= len(e.deck)
	avoidIdx := 0
	if hasAvoid {
		avoidIdx = e.deck[e.deckPos-1]
	}
	e.shuffleDeck(avoidIdx, hasAvoid)
}

func (e *Engine) dealNextMovie(deckReshuffled bool) {
	m := e.movies[e.deck[e.deckPos]]
	e.deckPos++

	e.roundCut = e.nextCut
	e.roundMode = e.nextMode
	e.lastPlayedMode = e.nextMode
	e.current = m
	e.roundClues = sortedCluesCopy(m.Clues)
	e.revealedClueCount = 0
	e.targetChars = extractGuessableRunes(m.Title)
	e.preRevealed = e.pickPreRevealed(e.targetChars, e.roundCut)
	e.guessed = make(map[rune]bool)
	e.status = StatusPlaying
	e.roundWrongCount = 0
	e.lastResult = GuessNone
	e.lastGuess = ""
	e.roundNumber++
	e.deckComplete = false
	e.deckFinishedPending = false
	e.deckReshuffled = deckReshuffled
	e.survivalBonusEarned = false
}

func (e *Engine) shuffleDeck(avoidIdx int, hasAvoid bool) {
	e.rng.Shuffle(len(e.deck), func(i, j int) {
		e.deck[i], e.deck[j] = e.deck[j], e.deck[i]
	})
	// Avoid immediately repeating the previous round's movie across reshuffles.
	if hasAvoid && len(e.deck) > 1 && e.deck[0] == avoidIdx {
		swapWith := 1 + e.rng.Intn(len(e.deck)-1)
		e.deck[0], e.deck[swapWith] = e.deck[swapWith], e.deck[0]
	}
	e.deckPos = 0
}

func (e *Engine) resetSessionStats() {
	e.roundNumber = 0
	e.wins = 0
	e.losses = 0
	e.skipped = 0
	e.streak = 0
	e.bestStreak = 0
}

// Guess validates and applies a single character guess (A-Z or 0-9).
func (e *Engine) Guess(raw string) View {
	if e.status != StatusPlaying {
		return e.View()
	}

	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) != 1 {
		e.lastResult = GuessInvalid
		e.lastGuess = trimmed
		return e.View()
	}

	r, _ := utf8.DecodeRuneInString(trimmed)
	r = unicode.ToUpper(r)
	if !isGuessableRune(r) {
		e.lastResult = GuessInvalid
		e.lastGuess = trimmed
		return e.View()
	}

	e.lastGuess = string(r)
	if e.preRevealed[r] || e.guessed[r] {
		e.lastResult = GuessDuplicate
		return e.View()
	}

	e.guessed[r] = true
	if e.targetChars[r] {
		e.lastResult = GuessHit
		if e.isAllRevealed() {
			e.status = StatusWon
			e.wins++
			e.streak++
			if e.streak > e.bestStreak {
				e.bestStreak = e.streak
			}
			if e.roundMode == ModeSurvival {
				e.survivalRun++
				if e.survivalRun > e.bestSurvivalRun {
					e.bestSurvivalRun = e.survivalRun
				}
				e.survivalBonusEarned = e.roundWrongCount == 0 && e.wrongCount > 0
			}
		}
		return e.View()
	}

	e.lastResult = GuessMiss
	e.wrongCount++
	e.roundWrongCount++
	if e.wrongCount >= e.cfg.MaxWrong {
		e.status = StatusLost
		e.losses++
		e.streak = 0
		if e.roundMode == ModeSurvival {
			e.survivalBonusEarned = false
		}
	}
	return e.View()
}

// RevealNextClue reveals the next progressive clue for the active movie at the
// cost of one wrong guess. It is disabled when no clues remain, the round is
// not playing, or revealing a clue would spend the player's final attempt.
func (e *Engine) RevealNextClue() View {
	if !e.canRevealClue() {
		return e.View()
	}
	e.revealedClueCount++
	e.wrongCount += defaultClueCost
	e.roundWrongCount += defaultClueCost
	e.lastResult = GuessClue
	e.lastGuess = e.roundClues[e.revealedClueCount-1].Type
	return e.View()
}

func (e *Engine) canRevealClue() bool {
	return e.status == StatusPlaying &&
		e.revealedClueCount < len(e.roundClues) &&
		e.wrongCount+defaultClueCost < e.cfg.MaxWrong
}

func sortedCluesCopy(in []movie.Clue) []movie.Clue {
	if len(in) == 0 {
		return nil
	}
	out := make([]movie.Clue, len(in))
	copy(out, in)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Level < out[j].Level
	})
	return out
}

// View returns a frontend-safe snapshot of the current game state.
func (e *Engine) View() View {
	tiles := e.buildTiles()

	guessedList := make([]string, 0, len(e.guessed))
	correctList := make([]string, 0, len(e.guessed))
	wrongList := make([]string, 0, len(e.guessed))
	for r := range e.guessed {
		s := string(r)
		guessedList = append(guessedList, s)
		if e.targetChars[r] {
			correctList = append(correctList, s)
		} else {
			wrongList = append(wrongList, s)
		}
	}
	sort.Strings(guessedList)
	sort.Strings(correctList)
	sort.Strings(wrongList)

	preRevealedList := make([]string, 0, len(e.preRevealed))
	for r := range e.preRevealed {
		preRevealedList = append(preRevealedList, string(r))
	}
	sort.Strings(preRevealedList)

	deckComplete := e.deckComplete || (e.roundMode == ModeStandard &&
		len(e.deck) > 0 &&
		e.deckPos >= len(e.deck) &&
		(e.status == StatusWon || e.status == StatusLost))

	var revealedClues []movie.Clue
	if e.status == StatusLost && len(e.roundClues) > 0 {
		revealedClues = make([]movie.Clue, len(e.roundClues))
		copy(revealedClues, e.roundClues)
	} else {
		revealedClues = make([]movie.Clue, 0, e.revealedClueCount)
		if e.revealedClueCount > 0 && e.revealedClueCount <= len(e.roundClues) {
			revealedClues = append(revealedClues, e.roundClues[:e.revealedClueCount]...)
		}
	}
	nextClueType := ""
	if e.status == StatusPlaying && e.revealedClueCount < len(e.roundClues) {
		nextClueType = e.roundClues[e.revealedClueCount].Type
	}

	carryoverRemaining := 0
	if e.roundMode == ModeSurvival && e.status == StatusWon {
		carryoverRemaining = e.cfg.MaxWrong - e.wrongCount
		if e.survivalBonusEarned {
			carryoverRemaining++
		}
		if carryoverRemaining < 0 {
			carryoverRemaining = 0
		}
		if carryoverRemaining > e.cfg.MaxWrong {
			carryoverRemaining = e.cfg.MaxWrong
		}
	}

	view := View{
		Status:              e.status,
		DisplayTitle:        tiles,
		GuessedLetters:      guessedList,
		PreRevealedLetters:  preRevealedList,
		CorrectLetters:      correctList,
		WrongLetters:        wrongList,
		WrongCount:          e.wrongCount,
		MaxWrong:            e.cfg.MaxWrong,
		LastGuessResult:     e.lastResult,
		LastGuess:           e.lastGuess,
		RoundNumber:         e.roundNumber,
		Wins:                e.wins,
		Losses:              e.losses,
		Skipped:             e.skipped,
		Streak:              e.streak,
		BestStreak:          e.bestStreak,
		CatalogSize:         len(e.movies),
		RemainingInDeck:     len(e.deck) - e.deckPos,
		DeckComplete:        deckComplete,
		DeckReshuffled:      e.deckReshuffled,
		DifficultyCut:       e.roundCut,
		NextDifficultyCut:   e.nextCut,
		GameMode:            e.roundMode,
		NextGameMode:        e.nextMode,
		RoundWrongCount:     e.roundWrongCount,
		SurvivalRun:         e.survivalRun,
		BestSurvivalRun:     e.bestSurvivalRun,
		SurvivalBonusEarned: e.survivalBonusEarned,
		CarryoverRemaining:  carryoverRemaining,
		Clues:               revealedClues,
		TotalClues:          len(e.roundClues),
		CluesRevealed:       e.revealedClueCount,
		ClueCost:            defaultClueCost,
		MinGuessesForClue:   defaultClueCost + 1,
		CanRevealClue:       e.canRevealClue(),
		NextClueType:        nextClueType,
	}

	if e.status == StatusWon || e.status == StatusLost {
		view.Answer = e.current.Title
		view.Year = e.current.Year
	}

	return view
}

func (e *Engine) buildTiles() []Tile {
	if e.status == StatusIdle {
		return []Tile{}
	}

	hideStructure := e.roundCut == CutBlind && e.status == StatusPlaying
	tiles := make([]Tile, 0, len(e.current.Title))
	for _, r := range e.current.Title {
		kind := classifyRune(r)
		if kind == TileSpace || kind == TilePunct {
			if hideStructure {
				continue
			}
			tiles = append(tiles, Tile{
				Char:        string(r),
				Kind:        kind,
				Revealed:    true,
				PreRevealed: false,
			})
			continue
		}

		key := unicode.ToUpper(r)
		isPre := e.preRevealed[key]
		isRevealed := isPre || e.guessed[key]

		char := ""
		outKind := TileHidden
		if isRevealed || e.status == StatusWon || e.status == StatusLost {
			char = string(r)
			outKind = kind
		}

		tiles = append(tiles, Tile{
			Char:        char,
			Kind:        outKind,
			Revealed:    isRevealed,
			PreRevealed: isPre,
		})
	}
	return tiles
}

func (e *Engine) pickPreRevealed(targets map[rune]bool, cut DifficultyCut) map[rune]bool {
	out := make(map[rune]bool)
	if cut != CutMatinee || e.cfg.RevealFraction == 0 {
		return out
	}

	unique := make([]rune, 0, len(targets))
	for r := range targets {
		unique = append(unique, r)
	}
	// Deterministic base order before shuffling with e.rng so seeded tests are reproducible.
	sort.Slice(unique, func(i, j int) bool { return unique[i] < unique[j] })

	n := len(unique)
	count := preRevealCount(n, e.cfg.RevealFraction, e.cfg.MinHidden)
	if count <= 0 {
		return out
	}

	e.rng.Shuffle(n, func(i, j int) {
		unique[i], unique[j] = unique[j], unique[i]
	})

	for i := 0; i < count; i++ {
		out[unique[i]] = true
	}
	return out
}

func preRevealCount(uniqueCount int, fraction float64, minHidden int) int {
	if uniqueCount <= 2 || fraction <= 0 {
		return 0
	}
	if uniqueCount <= 4 {
		return 1
	}

	desired := int(math.Round(float64(uniqueCount) * fraction))
	if desired < 1 {
		desired = 1
	}

	maxReveal := uniqueCount - minHidden
	if maxReveal < 1 {
		maxReveal = 1
	}
	if desired > maxReveal {
		desired = maxReveal
	}
	return desired
}

func (e *Engine) isAllRevealed() bool {
	for r := range e.targetChars {
		if !e.preRevealed[r] && !e.guessed[r] {
			return false
		}
	}
	return true
}

func extractGuessableRunes(title string) map[rune]bool {
	set := make(map[rune]bool)
	for _, r := range title {
		u := unicode.ToUpper(r)
		if isGuessableRune(u) {
			set[u] = true
		}
	}
	return set
}

func classifyRune(r rune) TileKind {
	if unicode.IsSpace(r) {
		return TileSpace
	}
	u := unicode.ToUpper(r)
	if u >= 'A' && u <= 'Z' {
		return TileLetter
	}
	if u >= '0' && u <= '9' {
		return TileDigit
	}
	return TilePunct
}

func isGuessableRune(u rune) bool {
	return (u >= 'A' && u <= 'Z') || (u >= '0' && u <= '9')
}

func isValidDifficultyCut(cut DifficultyCut) bool {
	switch cut {
	case CutMatinee, CutDirectors, CutBlind:
		return true
	default:
		return false
	}
}

func isValidGameMode(mode GameMode) bool {
	switch mode {
	case ModeStandard, ModeSurvival:
		return true
	default:
		return false
	}
}
