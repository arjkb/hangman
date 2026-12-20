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
		case TileLetter, TileDigit:
			if !tile.Revealed && tile.Char != "" {
				t.Fatalf("unrevealed tile leaked char: %+v", tile)
			}
			if tile.Revealed && !tile.PreRevealed {
				t.Fatalf("expected initial revealed char to be marked preRevealed: %+v", tile)
			}
			if !tile.Revealed {
				hiddenCount++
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

	// Digit '7' must be hidden initially when RevealFraction is 0.
	if view.DisplayTitle[2].Kind != TileDigit || view.DisplayTitle[2].Revealed {
		t.Fatalf("expected digit '7' hidden initially, got %+v", view.DisplayTitle[2])
	}

	// Guessing '7' reveals it.
	view = eng.Guess("7")
	if view.LastGuessResult != GuessHit {
		t.Fatalf("expected hit for '7', got %s", view.LastGuessResult)
	}
	if !view.DisplayTitle[2].Revealed || view.DisplayTitle[2].Char != "7" {
		t.Fatalf("expected '7' revealed, got %+v", view.DisplayTitle[2])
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
