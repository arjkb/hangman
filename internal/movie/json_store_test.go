package movie_test

import (
	"errors"
	"testing"

	"hangman/data"
	"hangman/internal/movie"
)

func TestEmbeddedCatalogValid(t *testing.T) {
	store, err := movie.LoadJSONBytes(data.MoviesJSON)
	if err != nil {
		t.Fatalf("LoadJSONBytes(embedded) failed: %v", err)
	}
	if got := store.Count(); got != 100 {
		t.Fatalf("expected 100 movies in embedded catalog, got %d", got)
	}

	// Verify defensive copy in List().
	list := store.List()
	list[0].Title = "MUTATED"
	if orig, ok := store.GetByID(list[0].ID); !ok || orig.Title == "MUTATED" {
		t.Fatalf("expected List() to return a copy, store mutated")
	}

	// Verify catalog includes short, digit, and punctuation titles.
	hasDigit, hasPunct, hasShort := false, false, false
	for _, m := range list {
		if len([]rune(m.Title)) <= 3 {
			hasShort = true
		}
		for _, r := range m.Title {
			if r >= '0' && r <= '9' {
				hasDigit = true
			} else if r != ' ' && !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
				hasPunct = true
			}
		}
	}
	if !hasDigit || !hasPunct || !hasShort {
		t.Fatalf("expected catalog to include digit (%v), punctuation (%v), and short (%v) titles", hasDigit, hasPunct, hasShort)
	}
}

func TestLoadJSONBytesMinimalRequiredFields(t *testing.T) {
	raw := []byte(`{
		"schemaVersion": 1,
		"movies": [
			{ "id": "test-movie", "title": "Test Movie" }
		]
	}`)
	store, err := movie.LoadJSONBytes(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.Count() != 1 {
		t.Fatalf("expected 1 movie, got %d", store.Count())
	}
}

func TestLoadJSONBytesWithFutureMetadata(t *testing.T) {
	raw := []byte(`{
		"schemaVersion": 1,
		"movies": [
			{
				"id": "sample-film-2010",
				"title": "Sample Film",
				"year": 2010,
				"difficulty": "medium",
				"language": "en",
				"genres": ["Sci-Fi", "Thriller"],
				"director": "Jane Director",
				"cast": ["Actor One"],
				"tagline": "A sample tagline.",
				"clues": [{ "level": 1, "type": "era", "text": "A sample clue." }],
				"education": {
					"synopsis": "A short dummy synopsis.",
					"funFacts": ["A sample fun fact."],
					"awards": ["Sample award"],
					"culturalImpact": "Sample impact note.",
					"relatedMovies": ["other-sample-2000"]
				},
				"tags": ["sample", "demo"]
			}
		]
	}`)
	store, err := movie.LoadJSONBytes(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m, ok := store.GetByID("sample-film-2010")
	if !ok {
		t.Fatal("movie not found")
	}
	if len(m.Clues) != 1 || m.Education == nil || len(m.Education.FunFacts) != 1 {
		t.Fatalf("expected clues and education metadata to load, got %+v", m)
	}
}

func TestLoadJSONBytesValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		json    string
		wantErr error
	}{
		{
			name:    "unsupported schema version",
			json:    `{"schemaVersion": 2, "movies": [{"id":"a","title":"A"}]}`,
			wantErr: movie.ErrUnsupportedSchema,
		},
		{
			name:    "empty movies",
			json:    `{"schemaVersion": 1, "movies": []}`,
			wantErr: movie.ErrEmptyCatalog,
		},
		{
			name: "duplicate id",
			json: `{"schemaVersion": 1, "movies": [{"id":"dup","title":"One"},{"id":"dup","title":"Two"}]}`,
		},
		{
			name: "invalid id pattern",
			json: `{"schemaVersion": 1, "movies": [{"id":"Bad_ID","title":"One"}]}`,
		},
		{
			name: "empty title",
			json: `{"schemaVersion": 1, "movies": [{"id":"empty-title","title":"   "}]}`,
		},
		{
			name: "invalid difficulty",
			json: `{"schemaVersion": 1, "movies": [{"id":"bad-diff","title":"One","difficulty":"extreme"}]}`,
		},
		{
			name: "invalid year",
			json: `{"schemaVersion": 1, "movies": [{"id":"bad-year","title":"One","year":1800}]}`,
		},
		{
			name: "invalid clue level",
			json: `{"schemaVersion": 1, "movies": [{"id":"bad-clue","title":"One","clues":[{"level":0,"type":"era","text":"x"}]}]}`,
		},
		{
			name: "duplicate clue level",
			json: `{"schemaVersion": 1, "movies": [{"id":"dup-level","title":"One","clues":[{"level":1,"type":"era","text":"x"},{"level":1,"type":"genre","text":"y"}]}]}`,
		},
		{
			name: "invalid clue type",
			json: `{"schemaVersion": 1, "movies": [{"id":"bad-type","title":"One","clues":[{"level":1,"type":"theme","text":"x"}]}]}`,
		},
		{
			name: "unknown top-level field",
			json: `{"schemaVersion": 1, "extra": true, "movies": [{"id":"a","title":"A"}]}`,
		},
		{
			name: "unknown movie field",
			json: `{"schemaVersion": 1, "movies": [{"id":"a","title":"A","titel":"typo"}]}`,
		},
		{
			name: "unknown clue field",
			json: `{"schemaVersion": 1, "movies": [{"id":"a","title":"A","clues":[{"level":1,"type":"era","text":"x","extra":"y"}]}]}`,
		},
		{
			name: "clue type with surrounding whitespace",
			json: `{"schemaVersion": 1, "movies": [{"id":"a","title":"A","clues":[{"level":1,"type":" era ","text":"x"}]}]}`,
		},
		{
			name: "trailing json content",
			json: `{"schemaVersion": 1, "movies": [{"id":"a","title":"A"}]}{}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := movie.LoadJSONBytes([]byte(tc.json))
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error wrapping %v, got %v", tc.wantErr, err)
			}
		})
	}
}
