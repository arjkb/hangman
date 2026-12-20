package data

import _ "embed"

// MoviesJSON holds the embedded curated movie catalog.
//
//go:embed movies.json
var MoviesJSON []byte
