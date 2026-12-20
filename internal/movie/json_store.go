package movie

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const SupportedSchemaVersion = 1

var (
	idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

	validDifficulties = map[string]bool{
		"easy":   true,
		"medium": true,
		"hard":   true,
	}

	validClueTypes = map[string]bool{
		"era":      true,
		"genre":    true,
		"creative": true,
		"hook":     true,
	}

	ErrEmptyCatalog      = errors.New("movie catalog is empty")
	ErrUnsupportedSchema = errors.New("unsupported movie catalog schema version")
)

// JSONStore is an in-memory Repository loaded from a versioned JSON catalog.
type JSONStore struct {
	movies []Movie
	byID   map[string]Movie
}

// LoadJSONFile reads and validates a JSON movie catalog from disk.
func LoadJSONFile(path string) (*JSONStore, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read movie catalog %q: %w", path, err)
	}
	return LoadJSONBytes(raw)
}

// LoadJSONBytes parses and validates a JSON movie catalog payload.
func LoadJSONBytes(raw []byte) (*JSONStore, error) {
	var catalog Catalog
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&catalog); err != nil {
		return nil, fmt.Errorf("parse movie catalog json: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("parse movie catalog json: unexpected trailing content")
	}
	if catalog.SchemaVersion != SupportedSchemaVersion {
		return nil, fmt.Errorf("%w: got %d, want %d", ErrUnsupportedSchema, catalog.SchemaVersion, SupportedSchemaVersion)
	}
	if len(catalog.Movies) == 0 {
		return nil, ErrEmptyCatalog
	}

	movies := make([]Movie, 0, len(catalog.Movies))
	byID := make(map[string]Movie, len(catalog.Movies))

	for i, m := range catalog.Movies {
		m.ID = strings.TrimSpace(m.ID)
		m.Title = strings.TrimSpace(m.Title)

		if m.ID == "" {
			return nil, fmt.Errorf("movie[%d]: id is required", i)
		}
		if !idPattern.MatchString(m.ID) {
			return nil, fmt.Errorf("movie[%d]: invalid id %q (expected kebab-case)", i, m.ID)
		}
		if _, exists := byID[m.ID]; exists {
			return nil, fmt.Errorf("movie[%d]: duplicate id %q", i, m.ID)
		}
		if m.Title == "" {
			return nil, fmt.Errorf("movie %q: title is required", m.ID)
		}
		if m.Difficulty != "" && !validDifficulties[m.Difficulty] {
			return nil, fmt.Errorf("movie %q: invalid difficulty %q", m.ID, m.Difficulty)
		}
		if m.Year != 0 && (m.Year < 1888 || m.Year > 2100) {
			return nil, fmt.Errorf("movie %q: invalid year %d", m.ID, m.Year)
		}
		seenLevels := make(map[int]bool, len(m.Clues))
		for ci, c := range m.Clues {
			if c.Level < 1 {
				return nil, fmt.Errorf("movie %q clue[%d]: level must be >= 1", m.ID, ci)
			}
			if seenLevels[c.Level] {
				return nil, fmt.Errorf("movie %q clue[%d]: duplicate level %d", m.ID, ci, c.Level)
			}
			seenLevels[c.Level] = true
			clueType := strings.TrimSpace(c.Type)
			if !validClueTypes[clueType] {
				return nil, fmt.Errorf("movie %q clue[%d]: invalid type %q", m.ID, ci, c.Type)
			}
			if strings.TrimSpace(c.Text) == "" {
				return nil, fmt.Errorf("movie %q clue[%d]: text is required", m.ID, ci)
			}
		}

		movies = append(movies, m)
		byID[m.ID] = m
	}

	return &JSONStore{
		movies: movies,
		byID:   byID,
	}, nil
}

// List returns a copy of all movies in the store.
func (s *JSONStore) List() []Movie {
	out := make([]Movie, len(s.movies))
	copy(out, s.movies)
	return out
}

// GetByID returns the movie matching id, if present.
func (s *JSONStore) GetByID(id string) (Movie, bool) {
	m, ok := s.byID[id]
	return m, ok
}

// Count returns the total number of movies in the store.
func (s *JSONStore) Count() int {
	return len(s.movies)
}
