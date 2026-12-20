package movie

// Catalog is the top-level JSON document holding movie entries and schema version.
type Catalog struct {
	SchemaVersion int     `json:"schemaVersion"`
	Movies        []Movie `json:"movies"`
}

// Movie represents a single movie entry. Only ID and Title are required in Phase 1;
// all other fields are optional and reserved for future clue and education features.
type Movie struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Year       int        `json:"year,omitempty"`
	Difficulty string     `json:"difficulty,omitempty"`
	Language   string     `json:"language,omitempty"`
	Genres     []string   `json:"genres,omitempty"`
	Director   string     `json:"director,omitempty"`
	Cast       []string   `json:"cast,omitempty"`
	Tagline    string     `json:"tagline,omitempty"`
	Clues      []Clue     `json:"clues,omitempty"`
	Education  *Education `json:"education,omitempty"`
	Tags       []string   `json:"tags,omitempty"`
}

// Clue stores a progressive hint for future clue modes.
type Clue struct {
	Level int    `json:"level"`
	Type  string `json:"type"`
	Text  string `json:"text"`
}

// Education stores optional post-round educational metadata.
type Education struct {
	Synopsis       string   `json:"synopsis,omitempty"`
	FunFacts       []string `json:"funFacts,omitempty"`
	Awards         []string `json:"awards,omitempty"`
	CulturalImpact string   `json:"culturalImpact,omitempty"`
	RelatedMovies  []string `json:"relatedMovies,omitempty"`
}
