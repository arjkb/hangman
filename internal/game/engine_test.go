package game

import (
	"math/rand"
	"strings"
	"testing"

	"hangman/internal/movie"
)

type stubRepo struct {
	movies []movie.Movie
}

func (s stubRepo) List() []movie.Movie {
	out := make([]movie.Movie, len(s.movies))
	copy(out, s.movies)
	return out
}

func (s stubRepo) GetByID(id string) (movie.Movie, bool) {
	for _, m := range s.movies {
		if m.ID == id {
			return m, true
		}
	}
	return movie.Movie{}, false
}

func (s stubRepo) Count() int { return len(s.movies) }

func newTestEngine(t *testing.T, movies []movie.Movie, cfg Config) *Engine {
	t.Helper()
	if cfg.Rand == nil {
		cfg.Rand = rand.New(rand.NewSource(42))
	}
	eng, err := NewEngine(stubRepo{movies: movies}, cfg)
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}
	return eng
}

func TestPreRevealCountRules(t *testing.T) {
	cases := []struct {
		unique int
		want   int
	}{
		{0, 0},
		{1, 0},
		{2, 0}, // e.g., "Hi"
		{3, 1}, // e.g., "123"
		{4, 1}, // e.g., "Demo"
		{5, 1},
		{6, 2},
		{10, 3},
		{14, 4},
	}
	for _, tc := range cases {
		if got := preRevealCount(tc.unique, 0.25, 3); got != tc.want {
			t.Errorf("preRevealCount(%d, 0.25, 3) = %d, want %d", tc.unique, got, tc.want)
		}
	}
}

func TestAnswerHiddenDuringPlayAndPunctuationVisible(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "sample-space-title", Title: "2099: A Sample Title", Year: 2099},
	}, Config{MaxWrong: 6, RevealFraction: 0.25, MinHidden: 3})

	view, err := eng.StartNewGame()
	if err != nil {
		t.Fatalf("StartNewGame failed: %v", err)
	}
	if view.Status != StatusPlaying {
		t.Fatalf("expected status playing, got %s", view.Status)
	}
	if view.Answer != "" {
		t.Fatalf("answer leaked during play: %q", view.Answer)
	}
	if view.Year != 0 {
		t.Fatalf("year leaked during play: %d", view.Year)
	}

	hiddenCount := 0
	sawPunct := false
	sawSpace := false
	for _, tile := range view.DisplayTitle {
		switch tile.Kind {
		case TilePunct:
			sawPunct = true
			if !tile.Revealed || tile.Char != ":" {
				t.Fatalf("expected colon punct tile revealed, got %+v", tile)
			}
		case TileSpace:
			sawSpace = true
			if !tile.Revealed || tile.Char != " " {
				t.Fatalf("expected space tile revealed, got %+v", tile)
			}
		case TileHidden:
			if tile.Revealed || tile.Char != "" {
				t.Fatalf("hidden tile leaked state: %+v", tile)
			}
			hiddenCount++
		case TileLetter, TileDigit:
			if !tile.Revealed {
				t.Fatalf("unrevealed tile leaked kind %s: %+v", tile.Kind, tile)
			}
			if !tile.PreRevealed {
				t.Fatalf("expected initial revealed char to be marked preRevealed: %+v", tile)
			}
		}
	}
	if !sawPunct || !sawSpace {
		t.Fatalf("expected punctuation and space tiles in title")
	}
	if hiddenCount == 0 {
		t.Fatalf("expected some characters to remain hidden")
	}
}

func TestDigitsAreGuessableAndCaseInsensitive(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "sample-digit-word", Title: "Pe7er"},
	}, Config{MaxWrong: 6, RevealFraction: 0})

	view, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}

	// Digit '7' must be hidden initially with masked kind when RevealFraction is 0.
	if view.DisplayTitle[2].Kind != TileHidden || view.DisplayTitle[2].Revealed || view.DisplayTitle[2].Char != "" {
		t.Fatalf("expected digit '7' masked as TileHidden initially, got %+v", view.DisplayTitle[2])
	}

	// Guessing '7' reveals it and restores TileDigit kind.
	view = eng.Guess("7")
	if view.LastGuessResult != GuessHit {
		t.Fatalf("expected hit for '7', got %s", view.LastGuessResult)
	}
	if view.DisplayTitle[2].Kind != TileDigit || !view.DisplayTitle[2].Revealed || view.DisplayTitle[2].Char != "7" {
		t.Fatalf("expected '7' revealed as TileDigit, got %+v", view.DisplayTitle[2])
	}

	// Lowercase 'e' reveals both 'e' positions, preserving lowercase display.
	view = eng.Guess("e")
	if view.LastGuessResult != GuessHit {
		t.Fatalf("expected hit for 'e', got %s", view.LastGuessResult)
	}
	if !view.DisplayTitle[1].Revealed || !view.DisplayTitle[3].Revealed {
		t.Fatalf("expected both 'e' tiles revealed: %+v", view.DisplayTitle)
	}

	// Duplicate guess is a no-op with no penalty.
	view = eng.Guess("E")
	if view.LastGuessResult != GuessDuplicate || view.WrongCount != 0 {
		t.Fatalf("expected duplicate with 0 wrong, got result=%s wrong=%d", view.LastGuessResult, view.WrongCount)
	}

	// Complete the word and win.
	eng.Guess("p")
	view = eng.Guess("r")
	if view.Status != StatusWon {
		t.Fatalf("expected won, got %s", view.Status)
	}
	if view.Answer != "Pe7er" {
		t.Fatalf("expected answer Pe7er on win, got %q", view.Answer)
	}
	if view.Wins != 1 || view.Streak != 1 || view.BestStreak != 1 {
		t.Fatalf("unexpected stats after win: %+v", view)
	}
}

func TestInvalidAndDuplicatePreRevealedGuessesNoPenalty(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "demo", Title: "Demo"},
	}, Config{MaxWrong: 6, RevealFraction: 0.25, MinHidden: 3})

	view, _ := eng.StartNewGame()
	if len(view.PreRevealedLetters) != 1 {
		t.Fatalf("expected 1 pre-revealed letter for Demo, got %v", view.PreRevealedLetters)
	}

	// Re-guessing pre-revealed letter is duplicate, no penalty.
	view = eng.Guess(view.PreRevealedLetters[0])
	if view.LastGuessResult != GuessDuplicate || view.WrongCount != 0 {
		t.Fatalf("expected duplicate with no penalty, got %+v", view)
	}

	// Punctuation / multi-char guesses are invalid, no penalty.
	for _, bad := range []string{"", " ", "ab", ":", "!"} {
		view = eng.Guess(bad)
		if view.LastGuessResult != GuessInvalid || view.WrongCount != 0 {
			t.Fatalf("expected invalid for %q with 0 wrong, got %s/%d", bad, view.LastGuessResult, view.WrongCount)
		}
	}
}

func TestLossAfterSixWrongGuessesRevealsAnswer(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "ox", Title: "Ox", Year: 2009},
	}, Config{MaxWrong: 6, RevealFraction: 0.25, MinHidden: 3})

	view, _ := eng.StartNewGame()
	// "Ox" has only 2 unique letters, so 0 should be pre-revealed.
	if len(view.PreRevealedLetters) != 0 {
		t.Fatalf("expected 0 pre-revealed letters for Ox, got %v", view.PreRevealedLetters)
	}

	misses := []string{"A", "B", "C", "D", "E", "F"}
	for i, ch := range misses {
		view = eng.Guess(ch)
		if view.WrongCount != i+1 {
			t.Fatalf("after miss %d (%s), wrongCount=%d", i+1, ch, view.WrongCount)
		}
	}
	if view.Status != StatusLost {
		t.Fatalf("expected lost after 6 misses, got %s", view.Status)
	}
	if view.Answer != "Ox" || view.Year != 2009 {
		t.Fatalf("expected full answer/year on loss, got %q (%d)", view.Answer, view.Year)
	}
	if view.Losses != 1 || view.Streak != 0 {
		t.Fatalf("unexpected stats on loss: %+v", view)
	}
	// On loss, tile chars are populated so UI can reveal missed letters, while Revealed stays false.
	for _, tile := range view.DisplayTitle {
		if tile.Char == "" || tile.Revealed {
			t.Fatalf("expected unrevealed tile with populated char on loss, got %+v", tile)
		}
	}

	// Guesses after loss do not change state.
	after := eng.Guess("U")
	if after.Status != StatusLost || after.WrongCount != 6 {
		t.Fatalf("expected state frozen after loss, got %+v", after)
	}
}

func TestDeckExhaustionDoesNotRepeatImmediately(t *testing.T) {
	movies := []movie.Movie{
		{ID: "one", Title: "One"},
		{ID: "two", Title: "Two"},
		{ID: "three", Title: "Three"},
	}
	eng := newTestEngine(t, movies, Config{MaxWrong: 6, RevealFraction: 0})

	seen := make(map[string]bool)
	var prev string
	for round := 0; round < 3; round++ {
		eng.StartNewGame()
		// Lose quickly to inspect Answer.
		for _, ch := range []string{"Z", "X", "Q", "V", "B", "K"} {
			v := eng.Guess(ch)
			if v.Status == StatusLost {
				if seen[v.Answer] {
					t.Fatalf("repeated movie %q within single deck cycle", v.Answer)
				}
				seen[v.Answer] = true
				prev = v.Answer
				break
			}
		}
	}

	// Next round starts a reshuffled deck and must not repeat `prev`.
	eng.StartNewGame()
	var next string
	for _, ch := range []string{"Z", "X", "Q", "V", "B", "K"} {
		v := eng.Guess(ch)
		if v.Status == StatusLost {
			next = v.Answer
			break
		}
	}
	if strings.EqualFold(next, prev) {
		t.Fatalf("reshuffled deck immediately repeated %q", prev)
	}
}

func TestDifficultyCutTakesEffectNextRound(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "first", Title: "Sample One"},
		{ID: "second", Title: "Sample: Two-Part"},
	}, Config{MaxWrong: 6, RevealFraction: 0.25, MinHidden: 3})

	view, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if view.DifficultyCut != CutMatinee || view.NextDifficultyCut != CutMatinee {
		t.Fatalf("expected default matinee cut, got current=%s next=%s", view.DifficultyCut, view.NextDifficultyCut)
	}
	initialPre := len(view.PreRevealedLetters)
	initialTiles := len(view.DisplayTitle)
	if initialPre == 0 {
		t.Fatalf("expected pre-revealed hints in matinee cut")
	}

	// Switch to Blind Cut mid-round: active round must remain unchanged.
	updated, err := eng.SetDifficultyCut(CutBlind)
	if err != nil {
		t.Fatalf("SetDifficultyCut failed: %v", err)
	}
	if updated.Status != StatusPlaying {
		t.Fatalf("expected round to remain playing, got %s", updated.Status)
	}
	if updated.DifficultyCut != CutMatinee {
		t.Fatalf("expected active round cut to stay matinee, got %s", updated.DifficultyCut)
	}
	if updated.NextDifficultyCut != CutBlind {
		t.Fatalf("expected next round cut to be blind_cut, got %s", updated.NextDifficultyCut)
	}
	if len(updated.PreRevealedLetters) != initialPre || len(updated.DisplayTitle) != initialTiles {
		t.Fatalf("active round tiles/hints changed mid-round")
	}

	// Next movie picks up Blind Cut.
	next, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if next.DifficultyCut != CutBlind || next.NextDifficultyCut != CutBlind {
		t.Fatalf("expected blind_cut on next round, got current=%s next=%s", next.DifficultyCut, next.NextDifficultyCut)
	}
	if len(next.PreRevealedLetters) != 0 {
		t.Fatalf("expected 0 pre-revealed hints in blind_cut, got %v", next.PreRevealedLetters)
	}
}

func TestDirectorsCutZeroPreRevealsPunctuationVisible(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "sample-dir", Title: "Demo: Part-2"},
	}, Config{MaxWrong: 6, RevealFraction: 0.25, MinHidden: 3, DifficultyCut: CutDirectors})

	view, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if view.DifficultyCut != CutDirectors {
		t.Fatalf("expected directors_cut, got %s", view.DifficultyCut)
	}
	if len(view.PreRevealedLetters) != 0 {
		t.Fatalf("expected 0 pre-revealed characters, got %v", view.PreRevealedLetters)
	}

	sawPunct := false
	sawSpace := false
	for _, tile := range view.DisplayTitle {
		if tile.Kind == TilePunct {
			sawPunct = true
			if !tile.Revealed {
				t.Fatalf("expected punctuation visible in directors_cut, got %+v", tile)
			}
		}
		if tile.Kind == TileSpace {
			sawSpace = true
			if !tile.Revealed {
				t.Fatalf("expected space visible in directors_cut, got %+v", tile)
			}
		}
		if (tile.Kind == TileLetter || tile.Kind == TileDigit) && tile.Revealed {
			t.Fatalf("expected guessable tile hidden at start of directors_cut, got %+v", tile)
		}
	}
	if !sawPunct || !sawSpace {
		t.Fatalf("expected punctuation and space tiles visible in directors_cut")
	}
}

func TestBlindCutMasksPunctuationAndSpacesUntilRoundEnds(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "sample-blind", Title: "A-B: C"},
	}, Config{MaxWrong: 6, RevealFraction: 0.25, MinHidden: 3, DifficultyCut: CutBlind})

	view, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if len(view.DisplayTitle) != 3 {
		t.Fatalf("expected only 3 guessable tiles in blind_cut during play, got %d (%+v)", len(view.DisplayTitle), view.DisplayTitle)
	}
	for _, tile := range view.DisplayTitle {
		if tile.Kind == TilePunct || tile.Kind == TileSpace {
			t.Fatalf("blind_cut leaked structure tile during play: %+v", tile)
		}
		if tile.Revealed || tile.Char != "" {
			t.Fatalf("blind_cut leaked tile state during play: %+v", tile)
		}
	}

	// Winning restores full punctuation and spaces.
	eng.Guess("A")
	eng.Guess("B")
	won := eng.Guess("C")
	if won.Status != StatusWon {
		t.Fatalf("expected won, got %s", won.Status)
	}
	if len(won.DisplayTitle) != len("A-B: C") {
		t.Fatalf("expected full formatted tiles on win, got %d", len(won.DisplayTitle))
	}
	if won.DisplayTitle[1].Kind != TilePunct || won.DisplayTitle[1].Char != "-" {
		t.Fatalf("expected hyphen restored on win, got %+v", won.DisplayTitle[1])
	}
	if won.DisplayTitle[4].Kind != TileSpace || won.DisplayTitle[4].Char != " " {
		t.Fatalf("expected space restored on win, got %+v", won.DisplayTitle[4])
	}

	// Losing also restores full punctuation and spaces.
	eng.StartNewGame()
	var lost View
	for _, ch := range []string{"Z", "X", "Q", "V", "K", "J"} {
		lost = eng.Guess(ch)
	}
	if lost.Status != StatusLost {
		t.Fatalf("expected lost, got %s", lost.Status)
	}
	if len(lost.DisplayTitle) != len("A-B: C") {
		t.Fatalf("expected full formatted tiles on loss, got %d", len(lost.DisplayTitle))
	}
	if lost.DisplayTitle[3].Kind != TilePunct || lost.DisplayTitle[3].Char != ":" {
		t.Fatalf("expected colon restored on loss, got %+v", lost.DisplayTitle[3])
	}
}

func TestInvalidDifficultyCutRejected(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "sample", Title: "Demo"},
	}, DefaultConfig())

	if _, err := eng.SetDifficultyCut(DifficultyCut("invalid")); err != ErrInvalidDifficultyCut {
		t.Fatalf("expected ErrInvalidDifficultyCut, got %v", err)
	}
	if got := eng.View().NextDifficultyCut; got != CutMatinee {
		t.Fatalf("expected nextDifficultyCut unchanged (matinee), got %s", got)
	}

	if _, err := NewEngine(stubRepo{movies: []movie.Movie{{ID: "s", Title: "Demo"}}}, Config{
		DifficultyCut: DifficultyCut("invalid"),
	}); err != ErrInvalidDifficultyCut {
		t.Fatalf("expected NewEngine to reject invalid difficulty cut, got %v", err)
	}
}

func TestSurvivalEndlessCarryoverBonusAndNewRunReset(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
		{ID: "three", Title: "Ef"},
		{ID: "four", Title: "Gh"},
		{ID: "five", Title: "Ij"},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeSurvival,
	})

	solveCurrent := func(missCount int) View {
		t.Helper()
		misses := []string{"Z", "X", "Q", "V", "K", "J"}
		for i := 0; i < missCount; i++ {
			eng.Guess(misses[i])
		}
		var v View
		for r := range eng.targetChars {
			v = eng.Guess(string(r))
			if v.Status == StatusWon {
				return v
			}
		}
		t.Fatalf("failed to solve movie, status=%s wrong=%d", v.Status, v.WrongCount)
		return v
	}

	// Movie 1: solve with 2 misses.
	v, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.GameMode != ModeSurvival || v.SurvivalRun != 0 || v.BestSurvivalRun != 0 {
		t.Fatalf("unexpected initial survival state: %+v", v)
	}
	v = solveCurrent(2)
	if v.WrongCount != 2 || v.RoundWrongCount != 2 || v.SurvivalRun != 1 || v.BestSurvivalRun != 1 || v.SurvivalBonusEarned {
		t.Fatalf("unexpected win 1 state: wrong=%d roundWrong=%d run=%d best=%d bonus=%v",
			v.WrongCount, v.RoundWrongCount, v.SurvivalRun, v.BestSurvivalRun, v.SurvivalBonusEarned)
	}

	// Movie 2: starts with 2 carried-over misses; solve flawlessly to earn +1 bonus.
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.WrongCount != 2 || v.RoundWrongCount != 0 || v.SurvivalRun != 1 {
		t.Fatalf("expected carryover wrong=2 run=1, got wrong=%d roundWrong=%d run=%d", v.WrongCount, v.RoundWrongCount, v.SurvivalRun)
	}
	v = solveCurrent(0)
	if !v.SurvivalBonusEarned || v.SurvivalRun != 2 || v.BestSurvivalRun != 2 {
		t.Fatalf("expected flawless bonus on movie 2 win, got run=%d best=%d bonus=%v",
			v.SurvivalRun, v.BestSurvivalRun, v.SurvivalBonusEarned)
	}

	// Movie 3: starts with 1 miss (2 - 1 bonus); continues endlessly past 3.
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.WrongCount != 1 || v.SurvivalRun != 2 {
		t.Fatalf("expected movie 3 wrong=1 run=2, got wrong=%d run=%d", v.WrongCount, v.SurvivalRun)
	}
	v = solveCurrent(0)
	if v.SurvivalRun != 3 || v.BestSurvivalRun != 3 || !v.SurvivalBonusEarned {
		t.Fatalf("expected run=3 best=3 bonus=true, got run=%d best=%d bonus=%v",
			v.SurvivalRun, v.BestSurvivalRun, v.SurvivalBonusEarned)
	}

	// Movie 4: starts with 0 misses (1 - 1 bonus); solve to reach run=4.
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.WrongCount != 0 || v.SurvivalRun != 3 {
		t.Fatalf("expected movie 4 wrong=0 run=3, got wrong=%d run=%d", v.WrongCount, v.SurvivalRun)
	}
	v = solveCurrent(1)
	if v.SurvivalRun != 4 || v.BestSurvivalRun != 4 {
		t.Fatalf("expected run=4 best=4, got run=%d best=%d", v.SurvivalRun, v.BestSurvivalRun)
	}

	// Calling StartNewRun even from a win screen resets run, budget, and stats while keeping best run.
	v, err = eng.StartNewRun()
	if err != nil {
		t.Fatal(err)
	}
	if v.SurvivalRun != 0 || v.WrongCount != 0 || v.BestSurvivalRun != 4 {
		t.Fatalf("expected StartNewRun reset with best preserved, got run=%d wrong=%d best=%d",
			v.SurvivalRun, v.WrongCount, v.BestSurvivalRun)
	}
	if v.Wins != 0 || v.Losses != 0 || v.Streak != 0 || v.BestStreak != 0 {
		t.Fatalf("expected StartNewRun to reset stats, got wins=%d losses=%d streak=%d bestStreak=%d",
			v.Wins, v.Losses, v.Streak, v.BestStreak)
	}
}

func TestSurvivalBonusCappedAtMaxWrong(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeSurvival,
	})

	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	for r := range eng.targetChars {
		v := eng.Guess(string(r))
		if v.Status == StatusWon {
			if v.WrongCount != 0 || v.SurvivalBonusEarned {
				t.Fatalf("expected no bonus beyond max budget, got wrong=%d bonus=%v", v.WrongCount, v.SurvivalBonusEarned)
			}
			break
		}
	}
	v, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.WrongCount != 0 || v.SurvivalRun != 1 {
		t.Fatalf("expected movie 2 with 0 wrong guesses and run=1, got wrong=%d run=%d", v.WrongCount, v.SurvivalRun)
	}
}

func TestSurvivalLossAndAbandonResetRun(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
		{ID: "three", Title: "Ef"},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeSurvival,
	})

	// Movie 1 win with 4 misses.
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []string{"Z", "X", "Q", "V"} {
		eng.Guess(ch)
	}
	for r := range eng.targetChars {
		if v := eng.Guess(string(r)); v.Status == StatusWon {
			break
		}
	}

	// Movie 2 starts with 4 misses; 2 more misses ends the run while preserving final run count for UI.
	v, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.WrongCount != 4 || v.SurvivalRun != 1 {
		t.Fatalf("expected movie 2 wrong=4 run=1, got wrong=%d run=%d", v.WrongCount, v.SurvivalRun)
	}
	eng.Guess("K")
	v = eng.Guess("J")
	if v.Status != StatusLost || v.SurvivalRun != 1 || v.BestSurvivalRun != 1 {
		t.Fatalf("expected survival lost keeping final run=1, got status=%s run=%d best=%d",
			v.Status, v.SurvivalRun, v.BestSurvivalRun)
	}

	// Next movie resets run, budget, and stats while preserving bestSurvivalRun.
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.SurvivalRun != 0 || v.WrongCount != 0 || v.BestSurvivalRun != 1 {
		t.Fatalf("expected reset after loss, got run=%d wrong=%d best=%d", v.SurvivalRun, v.WrongCount, v.BestSurvivalRun)
	}
	if v.Wins != 0 || v.Losses != 0 || v.Streak != 0 || v.BestStreak != 0 {
		t.Fatalf("expected stats reset after survival game over, got wins=%d losses=%d streak=%d bestStreak=%d",
			v.Wins, v.Losses, v.Streak, v.BestStreak)
	}

	// Abandoning mid-round resets run and budget.
	eng.Guess("Z")
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.SurvivalRun != 0 || v.WrongCount != 0 {
		t.Fatalf("expected reset after mid-round skip, got run=%d wrong=%d", v.SurvivalRun, v.WrongCount)
	}
}

func TestGameModeLockedInGameAndMenuReset(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
	}, DefaultConfig())

	// Allowed while idle on the start screen.
	v, err := eng.SetGameMode(ModeSurvival)
	if err != nil {
		t.Fatalf("expected SetGameMode allowed while idle, got %v", err)
	}
	if v.GameMode != ModeSurvival || v.NextGameMode != ModeSurvival || v.Status != StatusIdle {
		t.Fatalf("unexpected state after idle SetGameMode: %+v", v)
	}

	// Starting a game locks mode.
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.GameMode != ModeSurvival || v.SurvivalRun != 0 || v.WrongCount != 0 {
		t.Fatalf("expected survival mode active, got %+v", v)
	}
	if _, err := eng.SetGameMode(ModeStandard); err != ErrModeLockedDuringGame {
		t.Fatalf("expected ErrModeLockedDuringGame while playing, got %v", err)
	}

	// Win the round; mode stays locked while not in menu.
	for r := range eng.targetChars {
		v = eng.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if _, err := eng.SetGameMode(ModeStandard); err != ErrModeLockedDuringGame {
		t.Fatalf("expected ErrModeLockedDuringGame after win, got %v", err)
	}
	if v.BestSurvivalRun != 1 {
		t.Fatalf("expected bestSurvivalRun=1, got %d", v.BestSurvivalRun)
	}

	// Returning to menu goes back to idle, preserves bestSurvivalRun, and unlocks SetGameMode.
	v = eng.ReturnToMenu()
	if v.Status != StatusIdle || v.SurvivalRun != 0 || v.WrongCount != 0 || v.BestSurvivalRun != 1 {
		t.Fatalf("unexpected state after ReturnToMenu: %+v", v)
	}
	if _, err := eng.SetGameMode(ModeStandard); err != nil {
		t.Fatalf("expected SetGameMode allowed after ReturnToMenu, got %v", err)
	}
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.GameMode != ModeStandard || v.SurvivalRun != 0 || v.WrongCount != 0 {
		t.Fatalf("expected clean start in standard mode, got %+v", v)
	}

	// Invalid mode rejected.
	if _, err := eng.SetGameMode(GameMode("arcade")); err != ErrInvalidGameMode {
		t.Fatalf("expected ErrInvalidGameMode, got %v", err)
	}
	if _, err := NewEngine(stubRepo{movies: []movie.Movie{{ID: "s", Title: "Demo"}}}, Config{
		GameMode: GameMode("arcade"),
	}); err != ErrInvalidGameMode {
		t.Fatalf("expected NewEngine to reject invalid game mode, got %v", err)
	}
}

func TestStandardDeckCompleteAndResetOnReplay(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
		{ID: "three", Title: "Ef"},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeStandard,
	})

	// Rounds 1 and 2: win both, deck not yet complete.
	for round := 1; round <= 2; round++ {
		v, err := eng.StartNewGame()
		if err != nil {
			t.Fatal(err)
		}
		if v.DeckComplete {
			t.Fatalf("round %d should not mark deck complete while playing", round)
		}
		for r := range eng.targetChars {
			v = eng.Guess(string(r))
			if v.Status == StatusWon {
				break
			}
		}
		if v.Status != StatusWon || v.DeckComplete {
			t.Fatalf("round %d unexpected win/deckComplete: status=%s complete=%v", round, v.Status, v.DeckComplete)
		}
	}

	// Round 3 (last card): DeckComplete stays false while playing, becomes true on finish (loss).
	v, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.RemainingInDeck != 0 || v.DeckComplete {
		t.Fatalf("expected remaining=0 and complete=false while playing last movie, got rem=%d complete=%v",
			v.RemainingInDeck, v.DeckComplete)
	}
	for _, ch := range []string{"Z", "X", "Q", "V", "B", "K"} {
		v = eng.Guess(ch)
		if v.Status == StatusLost {
			break
		}
	}
	if v.Status != StatusLost || !v.DeckComplete || v.Wins != 2 || v.Losses != 1 || v.BestStreak != 2 {
		t.Fatalf("expected deck complete summary wins=2 losses=1 bestStreak=2, got status=%s complete=%v wins=%d losses=%d bestStreak=%d",
			v.Status, v.DeckComplete, v.Wins, v.Losses, v.BestStreak)
	}

	// Starting again reshuffles and resets Standard scorecard for the new pass.
	v, err = eng.StartNewRun()
	if err != nil {
		t.Fatal(err)
	}
	if v.DeckComplete || v.DeckReshuffled || v.RoundNumber != 1 || v.Wins != 0 || v.Losses != 0 || v.Streak != 0 || v.BestStreak != 0 {
		t.Fatalf("expected fresh Standard deck after replay, got %+v", v)
	}
}

func TestSurvivalDeckReshufflesWithoutEndingRun(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeSurvival,
	})

	var lastAnswer string
	for i := 0; i < 2; i++ {
		v, err := eng.StartNewGame()
		if err != nil {
			t.Fatal(err)
		}
		if v.DeckReshuffled {
			t.Fatalf("unexpected DeckReshuffled before deck ended on movie %d", i+1)
		}
		for r := range eng.targetChars {
			v = eng.Guess(string(r))
			if v.Status == StatusWon {
				lastAnswer = v.Answer
				break
			}
		}
		if v.DeckComplete {
			t.Fatalf("survival mode must never set DeckComplete")
		}
		if i == 1 && v.RemainingInDeck != 0 {
			t.Fatalf("expected remaining=0 after final movie, got %d", v.RemainingInDeck)
		}
	}

	// Movie 3 reshuffles transparently, preserves run, flags DeckReshuffled, and avoids repeating movie 2.
	v, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if !v.DeckReshuffled || v.DeckComplete || v.SurvivalRun != 2 || v.WrongCount != 0 {
		t.Fatalf("expected reshuffled continuing survival run, got reshuffled=%v complete=%v run=%d wrong=%d",
			v.DeckReshuffled, v.DeckComplete, v.SurvivalRun, v.WrongCount)
	}
	for r := range eng.targetChars {
		v = eng.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if strings.EqualFold(v.Answer, lastAnswer) {
		t.Fatalf("reshuffled survival deck immediately repeated %q", lastAnswer)
	}

	// Movie 4 clears the DeckReshuffled flag.
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.DeckReshuffled || v.SurvivalRun != 3 {
		t.Fatalf("expected DeckReshuffled cleared on movie 4, got reshuffled=%v run=%d", v.DeckReshuffled, v.SurvivalRun)
	}
}

func TestStandardSkippedMoviesTrackedAndResetStreak(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
		{ID: "three", Title: "Ef"},
		{ID: "four", Title: "Gh"},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeStandard,
	})

	// Round 1: win (streak = 1, skipped = 0).
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	var v View
	for r := range eng.targetChars {
		v = eng.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if v.Wins != 1 || v.Streak != 1 || v.Skipped != 0 {
		t.Fatalf("round 1 unexpected state: wins=%d streak=%d skipped=%d", v.Wins, v.Streak, v.Skipped)
	}

	// Round 2: start then skip mid-round via StartNewRun (skipped = 1, streak = 0).
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	v, err := eng.StartNewRun()
	if err != nil {
		t.Fatal(err)
	}
	if v.Skipped != 1 || v.Streak != 0 || v.BestStreak != 1 {
		t.Fatalf("expected skipped=1 streak=0 bestStreak=1 after mid-round skip, got skipped=%d streak=%d bestStreak=%d",
			v.Skipped, v.Streak, v.BestStreak)
	}

	// Round 3 (already started above): exit to menu mid-round (skipped = 2, streak = 0).
	v = eng.ReturnToMenu()
	if v.Skipped != 2 || v.Streak != 0 {
		t.Fatalf("expected skipped=2 after leaving mid-round to menu, got skipped=%d streak=%d", v.Skipped, v.Streak)
	}

	// Round 4: resume and lose to complete deck (wins=1, losses=1, skipped=2).
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []string{"Z", "X", "Q", "V", "B", "K"} {
		v = eng.Guess(ch)
		if v.Status == StatusLost {
			break
		}
	}
	if !v.DeckComplete || v.Wins != 1 || v.Losses != 1 || v.Skipped != 2 || v.BestStreak != 1 {
		t.Fatalf("unexpected deck complete state: complete=%v wins=%d losses=%d skipped=%d bestStreak=%d",
			v.DeckComplete, v.Wins, v.Losses, v.Skipped, v.BestStreak)
	}

	// Replay resets skipped count back to 0.
	v, err = eng.StartNewRun()
	if err != nil {
		t.Fatal(err)
	}
	if v.Skipped != 0 || v.Wins != 0 || v.Losses != 0 || v.RoundNumber != 1 {
		t.Fatalf("expected skipped reset on replay, got skipped=%d wins=%d losses=%d round=%d",
			v.Skipped, v.Wins, v.Losses, v.RoundNumber)
	}
}

func TestModeSwitchIsolatesDeckAndStatsPreservingBestRun(t *testing.T) {
	eng := newTestEngine(t, []movie.Movie{
		{ID: "one", Title: "Ab"},
		{ID: "two", Title: "Cd"},
		{ID: "three", Title: "Ef"},
		{ID: "four", Title: "Gh"},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeStandard,
	})

	// Idle toggle before first game still starts cleanly at Round 1, Deck (N-1)/N.
	if _, err := eng.SetGameMode(ModeSurvival); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.SetGameMode(ModeStandard); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.SetGameMode(ModeSurvival); err != nil {
		t.Fatal(err)
	}

	// Survival: win movie 1 with 2 wrong guesses, then win movie 2 cleanly (bestSurvivalRun=2).
	v, err := eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.RoundNumber != 1 || v.RemainingInDeck != 3 {
		t.Fatalf("expected fresh Survival deck Round 1 Rem 3, got round=%d rem=%d", v.RoundNumber, v.RemainingInDeck)
	}
	eng.Guess("Z")
	eng.Guess("X")
	for r := range eng.targetChars {
		v = eng.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	var lastSurvivalAnswer string
	for r := range eng.targetChars {
		v = eng.Guess(string(r))
		if v.Status == StatusWon {
			lastSurvivalAnswer = v.Answer
			break
		}
	}
	if v.SurvivalRun != 2 || v.BestSurvivalRun != 2 || v.RemainingInDeck != 2 {
		t.Fatalf("unexpected Survival state before switch: run=%d best=%d rem=%d",
			v.SurvivalRun, v.BestSurvivalRun, v.RemainingInDeck)
	}

	// Switch Survival -> Standard: deck reshuffles, all stats reset, bestSurvivalRun preserved.
	eng.ReturnToMenu()
	if _, err := eng.SetGameMode(ModeStandard); err != nil {
		t.Fatal(err)
	}
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.GameMode != ModeStandard || v.RoundNumber != 1 || v.RemainingInDeck != 3 {
		t.Fatalf("expected clean Standard start Round 1 Rem 3, got mode=%s round=%d rem=%d",
			v.GameMode, v.RoundNumber, v.RemainingInDeck)
	}
	if v.Wins != 0 || v.Losses != 0 || v.Skipped != 0 || v.Streak != 0 || v.BestStreak != 0 ||
		v.WrongCount != 0 || v.RoundWrongCount != 0 || v.SurvivalRun != 0 ||
		v.SurvivalBonusEarned || v.DeckReshuffled || v.BestSurvivalRun != 2 {
		t.Fatalf("expected isolated Standard stats with bestSurvivalRun=2, got %+v", v)
	}
	// Resolve movie 1 to verify it did not immediately repeat the last Survival movie.
	for r := range eng.targetChars {
		v = eng.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if strings.EqualFold(v.Answer, lastSurvivalAnswer) {
		t.Fatalf("mode switch immediately repeated %q", lastSurvivalAnswer)
	}

	// Play Standard round 2 (lose), start round 3, then exit to menu.
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []string{"Z", "X", "Q", "V", "B", "K"} {
		v = eng.Guess(ch)
		if v.Status == StatusLost {
			break
		}
	}
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	eng.ReturnToMenu()

	// Idle toggle Standard -> Survival -> Standard must NOT wipe the in-progress Standard deck.
	if _, err := eng.SetGameMode(ModeSurvival); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.SetGameMode(ModeStandard); err != nil {
		t.Fatal(err)
	}
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.GameMode != ModeStandard || v.RoundNumber != 4 || v.RemainingInDeck != 0 ||
		v.Wins != 1 || v.Losses != 1 || v.Skipped != 1 || v.BestStreak != 1 {
		t.Fatalf("expected in-progress Standard deck preserved across idle toggle, got %+v", v)
	}

	// Switch Standard -> Survival: deck reshuffles, all stats reset, bestSurvivalRun preserved.
	eng.ReturnToMenu()
	if _, err := eng.SetGameMode(ModeSurvival); err != nil {
		t.Fatal(err)
	}
	v, err = eng.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.GameMode != ModeSurvival || v.RoundNumber != 1 || v.RemainingInDeck != 3 {
		t.Fatalf("expected clean Survival start Round 1 Rem 3, got mode=%s round=%d rem=%d",
			v.GameMode, v.RoundNumber, v.RemainingInDeck)
	}
	if v.Wins != 0 || v.Losses != 0 || v.Skipped != 0 || v.Streak != 0 || v.BestStreak != 0 ||
		v.WrongCount != 0 || v.RoundWrongCount != 0 || v.SurvivalRun != 0 ||
		v.SurvivalBonusEarned || v.DeckReshuffled || v.DeckComplete || v.BestSurvivalRun != 2 {
		t.Fatalf("expected isolated Survival stats with bestSurvivalRun=2, got %+v", v)
	}
}

func TestCluesMaskingCostFinalGuessGuardAndAllCuts(t *testing.T) {
	sampleClues := []movie.Clue{
		{Level: 3, Type: "creative", Text: "Sample director"},
		{Level: 1, Type: "era", Text: "Sample decade"},
		{Level: 4, Type: "hook", Text: "Sample original premise."},
		{Level: 2, Type: "genre", Text: "Sample genre tone"},
	}

	for _, cut := range []DifficultyCut{CutMatinee, CutDirectors, CutBlind} {
		eng := newTestEngine(t, []movie.Movie{
			{ID: "sample-one", Title: "Alpha Beta", Clues: sampleClues},
		}, Config{
			MaxWrong:       6,
			RevealFraction: 0.25,
			DifficultyCut:  cut,
			GameMode:       ModeStandard,
		})

		v, err := eng.StartNewGame()
		if err != nil {
			t.Fatalf("cut %s StartNewGame failed: %v", cut, err)
		}
		if len(v.Clues) != 0 || v.TotalClues != 4 || v.CluesRevealed != 0 || !v.CanRevealClue || v.NextClueType != "era" || v.ClueCost != 1 {
			t.Fatalf("cut %s unexpected initial clue state: %+v", cut, v)
		}

		// Reveal clues 1..4 in ascending level order regardless of input order.
		wantTypes := []string{"era", "genre", "creative", "hook"}
		for i, wantType := range wantTypes {
			v = eng.RevealNextClue()
			if v.LastGuessResult != GuessClue || v.LastGuess != wantType {
				t.Fatalf("cut %s clue %d expected GuessClue/%s, got %s/%s", cut, i+1, wantType, v.LastGuessResult, v.LastGuess)
			}
			if v.CluesRevealed != i+1 || len(v.Clues) != i+1 || v.Clues[i].Type != wantType {
				t.Fatalf("cut %s clue %d mismatch: revealed=%d len=%d", cut, i+1, v.CluesRevealed, len(v.Clues))
			}
			if v.WrongCount != i+1 || v.RoundWrongCount != i+1 {
				t.Fatalf("cut %s clue %d expected wrong=%d roundWrong=%d, got %d/%d",
					cut, i+1, i+1, i+1, v.WrongCount, v.RoundWrongCount)
			}
		}

		// All clues revealed: further calls are safe no-ops.
		if v.CanRevealClue || v.NextClueType != "" {
			t.Fatalf("cut %s expected CanRevealClue=false after all clues revealed", cut)
		}
		v = eng.RevealNextClue()
		if v.WrongCount != 4 || v.CluesRevealed != 4 {
			t.Fatalf("cut %s extra RevealNextClue should be no-op, got wrong=%d clues=%d", cut, v.WrongCount, v.CluesRevealed)
		}
	}

	// Final-guess guard: cannot spend the last remaining attempt on a clue.
	eng := newTestEngine(t, []movie.Movie{
		{ID: "sample-one", Title: "Ab", Clues: sampleClues},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeSurvival,
	})
	if _, err := eng.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	for _, ch := range []string{"Z", "X", "Q", "V", "K"} {
		eng.Guess(ch)
	}
	v := eng.View()
	if v.WrongCount != 5 || v.CanRevealClue {
		t.Fatalf("expected clue disabled at 5/6 wrong guesses, got wrong=%d canReveal=%v", v.WrongCount, v.CanRevealClue)
	}
	v = eng.RevealNextClue()
	if v.Status != StatusPlaying || v.WrongCount != 5 || v.CluesRevealed != 0 {
		t.Fatalf("expected guarded RevealNextClue to stay playing at 5/6 with 0 clues, got %+v", v)
	}

	// Survival: spending a clue forfeits the flawless (+1) bonus even with zero wrong letters.
	eng2 := newTestEngine(t, []movie.Movie{
		{ID: "sample-one", Title: "Ab", Clues: sampleClues},
		{ID: "sample-two", Title: "Cd", Clues: sampleClues},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeSurvival,
	})
	if _, err := eng2.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	eng2.RevealNextClue()
	for r := range eng2.targetChars {
		v = eng2.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if v.SurvivalBonusEarned || v.WrongCount != 1 || v.RoundWrongCount != 1 {
		t.Fatalf("expected clue use to prevent flawless bonus, got bonus=%v wrong=%d roundWrong=%d",
			v.SurvivalBonusEarned, v.WrongCount, v.RoundWrongCount)
	}

	// Next movie resets revealed clue state while keeping Survival carryover wrongCount.
	v, err := eng2.StartNewGame()
	if err != nil {
		t.Fatal(err)
	}
	if v.CluesRevealed != 0 || len(v.Clues) != 0 || v.WrongCount != 1 || !v.CanRevealClue {
		t.Fatalf("expected clue state reset on next movie, got %+v", v)
	}

	// Returning to menu clears clue state.
	v = eng2.ReturnToMenu()
	if v.CluesRevealed != 0 || len(v.Clues) != 0 || v.TotalClues != 0 || v.CanRevealClue {
		t.Fatalf("expected clue state cleared on ReturnToMenu, got %+v", v)
	}
}

func TestLossRevealsRemainingUnviewedClues(t *testing.T) {
	sampleClues := []movie.Clue{
		{Level: 1, Type: "era", Text: "Sample decade"},
		{Level: 2, Type: "genre", Text: "Sample genre tone"},
		{Level: 3, Type: "creative", Text: "Sample director"},
		{Level: 4, Type: "hook", Text: "Sample original premise."},
	}

	// Losing after revealing 1 clue returns all 4 clues while keeping CluesRevealed=1.
	engLoss := newTestEngine(t, []movie.Movie{
		{ID: "sample-loss", Title: "Ab", Clues: sampleClues},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeStandard,
	})
	if _, err := engLoss.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	v := engLoss.RevealNextClue()
	if len(v.Clues) != 1 || v.CluesRevealed != 1 {
		t.Fatalf("expected only 1 clue while playing, got len=%d revealed=%d", len(v.Clues), v.CluesRevealed)
	}
	for _, ch := range []string{"Z", "X", "Q", "V", "K"} {
		v = engLoss.Guess(ch)
	}
	if v.Status != StatusLost || v.CluesRevealed != 1 || len(v.Clues) != 4 || v.CanRevealClue || v.NextClueType != "" {
		t.Fatalf("expected all 4 clues revealed on loss with cluesRevealed=1, got status=%s revealed=%d len=%d canReveal=%v next=%q",
			v.Status, v.CluesRevealed, len(v.Clues), v.CanRevealClue, v.NextClueType)
	}

	// Winning after revealing 1 clue still returns only the 1 clue used.
	engWin := newTestEngine(t, []movie.Movie{
		{ID: "sample-win", Title: "Ab", Clues: sampleClues},
	}, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeStandard,
	})
	if _, err := engWin.StartNewGame(); err != nil {
		t.Fatal(err)
	}
	engWin.RevealNextClue()
	for r := range engWin.targetChars {
		v = engWin.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if v.Status != StatusWon || len(v.Clues) != 1 || v.CluesRevealed != 1 {
		t.Fatalf("expected only 1 clue shown on win, got status=%s len=%d revealed=%d",
			v.Status, len(v.Clues), v.CluesRevealed)
	}
}

func TestUnrevealedTilesMaskKindAcrossAllCuts(t *testing.T) {
	cuts := []DifficultyCut{CutMatinee, CutDirectors, CutBlind}
	for _, cut := range cuts {
		t.Run(string(cut), func(t *testing.T) {
			eng := newTestEngine(t, []movie.Movie{
				{ID: "sample-mixed-2099", Title: "Title 2099: Demo", Year: 2099},
			}, Config{
				MaxWrong:       6,
				RevealFraction: 0.25,
				MinHidden:      3,
				DifficultyCut:  cut,
				GameMode:       ModeStandard,
			})

			view, err := eng.StartNewGame()
			if err != nil {
				t.Fatalf("StartNewGame failed: %v", err)
			}

			hiddenCount := 0
			for i, tile := range view.DisplayTitle {
				if !tile.Revealed {
					hiddenCount++
					if tile.Kind != TileHidden || tile.Char != "" {
						t.Fatalf("tile[%d] leaked kind/char while playing: %+v", i, tile)
					}
				} else if tile.Kind == TileHidden {
					t.Fatalf("revealed tile[%d] should expose real kind: %+v", i, tile)
				}
			}
			if hiddenCount == 0 {
				t.Fatalf("expected unrevealed tiles for cut %s", cut)
			}

			// After losing, all tiles expose their real letter/digit kinds.
			for _, ch := range []string{"Z", "X", "Q", "V", "K", "J"} {
				view = eng.Guess(ch)
			}
			if view.Status != StatusLost {
				t.Fatalf("expected lost status, got %s", view.Status)
			}
			sawLetter, sawDigit := false, false
			for i, tile := range view.DisplayTitle {
				if tile.Kind == TileHidden {
					t.Fatalf("tile[%d] stayed hidden after loss: %+v", i, tile)
				}
				if tile.Kind == TileLetter {
					sawLetter = true
				}
				if tile.Kind == TileDigit {
					sawDigit = true
				}
			}
			if !sawLetter || !sawDigit {
				t.Fatalf("expected real letter and digit kinds after loss, sawLetter=%v sawDigit=%v", sawLetter, sawDigit)
			}
		})
	}
}

func TestStandardSkipFinalCardCompletesDeck(t *testing.T) {
	t.Run("via StartNewRun", func(t *testing.T) {
		eng := newTestEngine(t, []movie.Movie{
			{ID: "sample-one", Title: "Ab"},
			{ID: "sample-two", Title: "Cd"},
		}, Config{
			MaxWrong:       6,
			RevealFraction: 0,
			DifficultyCut:  CutDirectors,
			GameMode:       ModeStandard,
		})

		// Card 1: win.
		if _, err := eng.StartNewGame(); err != nil {
			t.Fatal(err)
		}
		var v View
		for r := range eng.targetChars {
			v = eng.Guess(string(r))
			if v.Status == StatusWon {
				break
			}
		}
		if v.Status != StatusWon || v.Wins != 1 || v.Streak != 1 {
			t.Fatalf("expected win on card 1, got status=%s wins=%d streak=%d", v.Status, v.Wins, v.Streak)
		}

		// Card 2 (last card): start then skip via StartNewRun.
		if v, err := eng.StartNewGame(); err != nil {
			t.Fatal(err)
		} else if v.RemainingInDeck != 0 || v.DeckComplete {
			t.Fatalf("expected remaining=0 and deckComplete=false while playing last card, got rem=%d complete=%v",
				v.RemainingInDeck, v.DeckComplete)
		}

		v, err := eng.StartNewRun()
		if err != nil {
			t.Fatal(err)
		}
		if !v.DeckComplete || v.Status != StatusIdle || v.Wins != 1 || v.Losses != 0 || v.Skipped != 1 || v.Streak != 0 || v.BestStreak != 1 {
			t.Fatalf("expected DeckComplete summary after skipping final card, got complete=%v status=%s wins=%d losses=%d skipped=%d streak=%d bestStreak=%d",
				v.DeckComplete, v.Status, v.Wins, v.Losses, v.Skipped, v.Streak, v.BestStreak)
		}

		// Shuffle & Play Again resets for a fresh deck.
		v, err = eng.StartNewRun()
		if err != nil {
			t.Fatal(err)
		}
		if v.DeckComplete || v.Status != StatusPlaying || v.RoundNumber != 1 || v.Wins != 0 || v.Skipped != 0 || v.BestStreak != 0 {
			t.Fatalf("expected fresh deck after replay, got complete=%v status=%s round=%d wins=%d skipped=%d bestStreak=%d",
				v.DeckComplete, v.Status, v.RoundNumber, v.Wins, v.Skipped, v.BestStreak)
		}
	})

	t.Run("via ReturnToMenu then StartNewGame", func(t *testing.T) {
		eng := newTestEngine(t, []movie.Movie{
			{ID: "sample-one", Title: "Ab"},
			{ID: "sample-two", Title: "Cd"},
		}, Config{
			MaxWrong:       6,
			RevealFraction: 0,
			DifficultyCut:  CutDirectors,
			GameMode:       ModeStandard,
		})

		// Card 1: win.
		if _, err := eng.StartNewGame(); err != nil {
			t.Fatal(err)
		}
		var v View
		for r := range eng.targetChars {
			v = eng.Guess(string(r))
			if v.Status == StatusWon {
				break
			}
		}

		// Card 2 (last card): return to menu mid-round.
		if _, err := eng.StartNewGame(); err != nil {
			t.Fatal(err)
		}
		v = eng.ReturnToMenu()
		if v.Status != StatusIdle || v.Skipped != 1 || v.Streak != 0 {
			t.Fatalf("expected idle with skipped=1 streak=0 after menu exit, got status=%s skipped=%d streak=%d",
				v.Status, v.Skipped, v.Streak)
		}

		// Re-entering Standard completes the deck instead of wiping stats.
		v, err := eng.StartNewGame()
		if err != nil {
			t.Fatal(err)
		}
		if !v.DeckComplete || v.Status != StatusIdle || v.Wins != 1 || v.Skipped != 1 || v.Streak != 0 || v.BestStreak != 1 {
			t.Fatalf("expected DeckComplete summary after menu exit on final card, got complete=%v status=%s wins=%d skipped=%d streak=%d bestStreak=%d",
				v.DeckComplete, v.Status, v.Wins, v.Skipped, v.Streak, v.BestStreak)
		}

		// Next StartNewRun reshuffles and resets cleanly.
		v, err = eng.StartNewRun()
		if err != nil {
			t.Fatal(err)
		}
		if v.DeckComplete || v.Status != StatusPlaying || v.RoundNumber != 1 || v.Wins != 0 || v.Skipped != 0 {
			t.Fatalf("expected fresh deck after replay, got complete=%v status=%s round=%d wins=%d skipped=%d",
				v.DeckComplete, v.Status, v.RoundNumber, v.Wins, v.Skipped)
		}
	})
}

func TestStartMovieTransitions(t *testing.T) {
	catalog := []movie.Movie{
		{ID: "sample-one", Title: "Ab"},
		{ID: "sample-two", Title: "Cd"},
	}

	cases := []struct {
		name            string
		prevMode        GameMode
		nextMode        GameMode
		prevStatus      Status
		allowContinue   bool
		deckExhausted   bool
		pendingFinish   bool
		bonusEarned     bool
		wrongBefore     int
		winsBefore      int
		streakBefore    int
		skippedBefore   int
		wantTransition  startTransition
		wantStatus      Status
		wantDeckComp    bool
		wantReshuffled  bool
		wantWins        int
		wantSkipped     int
		wantStreak      int
		wantWrong       int
		wantSurvivalRun int
	}{
		{
			name:           "initial standard start",
			prevMode:       "",
			nextMode:       ModeStandard,
			prevStatus:     StatusIdle,
			allowContinue:  true,
			wantTransition: transitionStandardNext,
			wantStatus:     StatusPlaying,
		},
		{
			name:           "initial survival start",
			prevMode:       "",
			nextMode:       ModeSurvival,
			prevStatus:     StatusIdle,
			allowContinue:  true,
			wantTransition: transitionFreshSurvivalRun,
			wantStatus:     StatusPlaying,
		},
		{
			name:           "mode switch standard to survival resets stats",
			prevMode:       ModeStandard,
			nextMode:       ModeSurvival,
			prevStatus:     StatusIdle,
			allowContinue:  true,
			winsBefore:     1,
			streakBefore:   1,
			skippedBefore:  1,
			wantTransition: transitionModeSwitch,
			wantStatus:     StatusPlaying,
			wantWins:       0,
			wantSkipped:    0,
			wantStreak:     0,
		},
		{
			name:           "mode switch survival to standard resets stats",
			prevMode:       ModeSurvival,
			nextMode:       ModeStandard,
			prevStatus:     StatusIdle,
			allowContinue:  true,
			winsBefore:     2,
			wrongBefore:    3,
			wantTransition: transitionModeSwitch,
			wantStatus:     StatusPlaying,
			wantWins:       0,
			wantWrong:      0,
		},
		{
			name:           "standard next after win preserves stats",
			prevMode:       ModeStandard,
			nextMode:       ModeStandard,
			prevStatus:     StatusWon,
			allowContinue:  true,
			winsBefore:     1,
			streakBefore:   1,
			wantTransition: transitionStandardNext,
			wantStatus:     StatusPlaying,
			wantWins:       1,
			wantStreak:     1,
		},
		{
			name:           "standard skip mid-deck increments skipped and breaks streak",
			prevMode:       ModeStandard,
			nextMode:       ModeStandard,
			prevStatus:     StatusPlaying,
			allowContinue:  false,
			winsBefore:     1,
			streakBefore:   1,
			wantTransition: transitionStandardSkip,
			wantStatus:     StatusPlaying,
			wantWins:       1,
			wantSkipped:    1,
			wantStreak:     0,
		},
		{
			name:           "standard skip final card completes deck",
			prevMode:       ModeStandard,
			nextMode:       ModeStandard,
			prevStatus:     StatusPlaying,
			allowContinue:  false,
			deckExhausted:  true,
			winsBefore:     1,
			streakBefore:   1,
			wantTransition: transitionDeckFinished,
			wantStatus:     StatusIdle,
			wantDeckComp:   true,
			wantWins:       1,
			wantSkipped:    1,
			wantStreak:     0,
		},
		{
			name:           "standard resume after menu exit on final card completes deck",
			prevMode:       ModeStandard,
			nextMode:       ModeStandard,
			prevStatus:     StatusIdle,
			allowContinue:  true,
			deckExhausted:  true,
			pendingFinish:  true,
			winsBefore:     1,
			skippedBefore:  1,
			wantTransition: transitionDeckFinished,
			wantStatus:     StatusIdle,
			wantDeckComp:   true,
			wantWins:       1,
			wantSkipped:    1,
		},
		{
			name:           "standard reshuffle after finished deck resets stats",
			prevMode:       ModeStandard,
			nextMode:       ModeStandard,
			prevStatus:     StatusWon,
			allowContinue:  false,
			deckExhausted:  true,
			winsBefore:     2,
			streakBefore:   2,
			wantTransition: transitionStandardReshuffle,
			wantStatus:     StatusPlaying,
			wantWins:       0,
			wantStreak:     0,
		},
		{
			name:            "survival continue after win carries guesses and applies bonus",
			prevMode:        ModeSurvival,
			nextMode:        ModeSurvival,
			prevStatus:      StatusWon,
			allowContinue:   true,
			bonusEarned:     true,
			wrongBefore:     3,
			winsBefore:      1,
			streakBefore:    1,
			wantTransition:  transitionContinueSurvival,
			wantStatus:      StatusPlaying,
			wantWins:        1,
			wantStreak:      1,
			wantWrong:       2,
			wantSurvivalRun: 1,
		},
		{
			name:            "survival continue across exhausted deck sets reshuffled",
			prevMode:        ModeSurvival,
			nextMode:        ModeSurvival,
			prevStatus:      StatusWon,
			allowContinue:   true,
			deckExhausted:   true,
			wrongBefore:     1,
			winsBefore:      2,
			streakBefore:    2,
			wantTransition:  transitionContinueSurvival,
			wantStatus:      StatusPlaying,
			wantReshuffled:  true,
			wantWins:        2,
			wantStreak:      2,
			wantWrong:       1,
			wantSurvivalRun: 2,
		},
		{
			name:           "survival won with allowContinue false starts fresh run",
			prevMode:       ModeSurvival,
			nextMode:       ModeSurvival,
			prevStatus:     StatusWon,
			allowContinue:  false,
			wrongBefore:    4,
			winsBefore:     2,
			streakBefore:   2,
			wantTransition: transitionFreshSurvivalRun,
			wantStatus:     StatusPlaying,
			wantWins:       0,
			wantStreak:     0,
			wantWrong:      0,
		},
		{
			name:           "survival lost starts fresh run and resets stats",
			prevMode:       ModeSurvival,
			nextMode:       ModeSurvival,
			prevStatus:     StatusLost,
			allowContinue:  true,
			wrongBefore:    6,
			winsBefore:     1,
			wantTransition: transitionFreshSurvivalRun,
			wantStatus:     StatusPlaying,
			wantWins:       0,
			wantWrong:      0,
		},
		{
			name:           "survival idle starts fresh run and resets stats",
			prevMode:       ModeSurvival,
			nextMode:       ModeSurvival,
			prevStatus:     StatusIdle,
			allowContinue:  true,
			winsBefore:     1,
			wantTransition: transitionFreshSurvivalRun,
			wantStatus:     StatusPlaying,
			wantWins:       0,
			wantWrong:      0,
		},
		{
			name:           "survival playing with allowContinue true keeps session stats and resets run",
			prevMode:       ModeSurvival,
			nextMode:       ModeSurvival,
			prevStatus:     StatusPlaying,
			allowContinue:  true,
			wrongBefore:    2,
			winsBefore:     1,
			streakBefore:   1,
			wantTransition: transitionFreshSurvivalRun,
			wantStatus:     StatusPlaying,
			wantWins:       1,
			wantStreak:     1,
			wantWrong:      0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eng := newTestEngine(t, catalog, Config{
				MaxWrong:       6,
				RevealFraction: 0,
				DifficultyCut:  CutDirectors,
				GameMode:       tc.nextMode,
			})
			eng.lastPlayedMode = tc.prevMode
			eng.roundMode = tc.prevMode
			eng.nextMode = tc.nextMode
			eng.status = tc.prevStatus
			eng.deckPos = 1
			if tc.deckExhausted {
				eng.deckPos = len(eng.deck)
			}
			eng.deckFinishedPending = tc.pendingFinish
			eng.survivalBonusEarned = tc.bonusEarned
			eng.wrongCount = tc.wrongBefore
			eng.wins = tc.winsBefore
			eng.streak = tc.streakBefore
			eng.skipped = tc.skippedBefore
			if tc.prevMode == ModeSurvival && tc.prevStatus == StatusWon {
				eng.survivalRun = tc.winsBefore
			}

			gotTransition := eng.classifyStartTransition(tc.allowContinue)
			if gotTransition != tc.wantTransition {
				t.Fatalf("classifyStartTransition(%v) = %v, want %v", tc.allowContinue, gotTransition, tc.wantTransition)
			}

			v, err := eng.startMovie(tc.allowContinue)
			if err != nil {
				t.Fatalf("startMovie failed: %v", err)
			}
			if v.Status != tc.wantStatus ||
				v.DeckComplete != tc.wantDeckComp ||
				v.DeckReshuffled != tc.wantReshuffled ||
				v.Wins != tc.wantWins ||
				v.Skipped != tc.wantSkipped ||
				v.Streak != tc.wantStreak ||
				v.WrongCount != tc.wantWrong ||
				v.SurvivalRun != tc.wantSurvivalRun {
				t.Fatalf("unexpected view: status=%s complete=%v reshuffled=%v wins=%d skipped=%d streak=%d wrong=%d run=%d (want status=%s complete=%v reshuffled=%v wins=%d skipped=%d streak=%d wrong=%d run=%d)",
					v.Status, v.DeckComplete, v.DeckReshuffled, v.Wins, v.Skipped, v.Streak, v.WrongCount, v.SurvivalRun,
					tc.wantStatus, tc.wantDeckComp, tc.wantReshuffled, tc.wantWins, tc.wantSkipped, tc.wantStreak, tc.wantWrong, tc.wantSurvivalRun)
			}
		})
	}
}

func TestViewDerivedFields(t *testing.T) {
	catalog := []movie.Movie{
		{ID: "sample-one", Title: "Ab"},
		{ID: "sample-two", Title: "Cd"},
		{ID: "sample-three", Title: "Ef"},
	}

	// Standard mode: MinGuessesForClue is always ClueCost + 1; CarryoverRemaining stays 0.
	std := newTestEngine(t, catalog, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeStandard,
	})
	v := std.View()
	if v.MinGuessesForClue != defaultClueCost+1 || v.CarryoverRemaining != 0 {
		t.Fatalf("standard idle derived fields mismatch: min=%d carryover=%d", v.MinGuessesForClue, v.CarryoverRemaining)
	}
	v, _ = std.StartNewGame()
	if v.MinGuessesForClue != defaultClueCost+1 || v.CarryoverRemaining != 0 {
		t.Fatalf("standard playing derived fields mismatch: min=%d carryover=%d", v.MinGuessesForClue, v.CarryoverRemaining)
	}
	for r := range std.targetChars {
		v = std.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if v.CarryoverRemaining != 0 || v.MinGuessesForClue != defaultClueCost+1 {
		t.Fatalf("standard win derived fields mismatch: min=%d carryover=%d", v.MinGuessesForClue, v.CarryoverRemaining)
	}

	// Survival mode: CarryoverRemaining reflects remaining guesses + flawless bonus capped at MaxWrong.
	surv := newTestEngine(t, catalog, Config{
		MaxWrong:       6,
		RevealFraction: 0,
		DifficultyCut:  CutDirectors,
		GameMode:       ModeSurvival,
	})
	v, _ = surv.StartNewGame()
	if v.CarryoverRemaining != 0 || v.MinGuessesForClue != defaultClueCost+1 {
		t.Fatalf("survival playing derived fields mismatch: min=%d carryover=%d", v.MinGuessesForClue, v.CarryoverRemaining)
	}

	// Round 1: win with 2 wrong guesses -> carryover = 6 - 2 = 4 (no flawless bonus).
	surv.Guess("Z")
	surv.Guess("X")
	for r := range surv.targetChars {
		v = surv.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if v.Status != StatusWon || v.SurvivalBonusEarned || v.CarryoverRemaining != 4 {
		t.Fatalf("survival round 1 expected carryover=4 bonus=false, got status=%s bonus=%v carryover=%d",
			v.Status, v.SurvivalBonusEarned, v.CarryoverRemaining)
	}

	// Round 2: flawless win while carrying 2 wrong -> bonus earned, carryover = 6 - 2 + 1 = 5.
	v, _ = surv.StartNewGame()
	for r := range surv.targetChars {
		v = surv.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if v.Status != StatusWon || !v.SurvivalBonusEarned || v.CarryoverRemaining != 5 {
		t.Fatalf("survival round 2 expected carryover=5 bonus=true, got status=%s bonus=%v carryover=%d",
			v.Status, v.SurvivalBonusEarned, v.CarryoverRemaining)
	}

	// Round 3: flawless win while carrying 1 wrong -> bonus earned, carryover capped at MaxWrong (6).
	v, _ = surv.StartNewGame()
	for r := range surv.targetChars {
		v = surv.Guess(string(r))
		if v.Status == StatusWon {
			break
		}
	}
	if v.Status != StatusWon || !v.SurvivalBonusEarned || v.CarryoverRemaining != 6 {
		t.Fatalf("survival round 3 expected carryover=6 (capped) bonus=true, got status=%s bonus=%v carryover=%d",
			v.Status, v.SurvivalBonusEarned, v.CarryoverRemaining)
	}

	// Verify explicit cap even if wrongCount were 0 with bonusEarned true.
	surv.wrongCount = 0
	surv.survivalBonusEarned = true
	if got := surv.View().CarryoverRemaining; got != 6 {
		t.Fatalf("expected CarryoverRemaining capped at 6, got %d", got)
	}

	// Survival loss resets CarryoverRemaining to 0.
	surv.status = StatusLost
	if got := surv.View().CarryoverRemaining; got != 0 {
		t.Fatalf("expected CarryoverRemaining=0 on loss, got %d", got)
	}
}
