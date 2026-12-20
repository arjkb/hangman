# Movie Hangman

A desktop Hangman game built with **Go**, **Wails v3**, and **Svelte 5 (TypeScript)**. Each round selects a famous English-language movie title from an embedded JSON catalog, reveals a small random subset of characters as starting hints, and gives you 6 wrong guesses to solve the rest.

## Features (Phase 1)

- **100-movie curated catalog** stored in `data/movies.json` (embedded into the app binary via `go:embed`) with an extensible schema (`data/movies.schema.json`) designed for future clues and educational metadata.
- **Random starting hints:** A small subset of unique characters is pre-revealed at the start of each round (spaces and punctuation are always shown).
- **Letters and digits:** Both `A–Z` and `0–9` are guessable via the on-screen keyboard or your physical keyboard.
- **Classic 6-guess limit** with progressive SVG figure, session win/loss/streak tracking, and non-repeating deck shuffling.
- **Authoritative Go backend:** Unrevealed characters and the round answer stay masked in Go until a round ends (`won` or `lost`).

## Project Structure

```text
.
├── main.go                  # Wails v3 application bootstrap & window config
├── Taskfile.yml             # Build/dev/package tasks (uses `tools.mod`)
├── tools.mod / tools.sum    # Pinned `wails3` CLI tool (kept out of `go.mod`)
├── data/
│   ├── embed.go             # //go:embed wrapper for movies.json
│   ├── movies.json          # Movie catalog (schemaVersion: 1)
│   └── movies.schema.json   # JSON Schema for catalog validation
├── internal/
│   ├── movie/               # Movie types, Repository interface, JSON store & tests
│   ├── game/                # Pure Go Hangman engine & unit tests
│   └── service/             # Wails-bound GameService wrapper
├── frontend/
│   ├── src/
│   │   ├── App.svelte       # Main screen & keyboard listener
│   │   ├── lib/
│   │   │   ├── gameApi.ts   # Wrapper around generated Wails TS bindings
│   │   │   └── components/  # StatusBar, HangmanFigure, WordBoard, Keyboard, RoundOverlay
│   │   └── styles/app.css
│   └── bindings/            # Auto-generated Wails v3 TypeScript bindings
└── build/                   # Wails v3 platform packaging configs & assets
```

## Prerequisites

See [INSTALLING.md](INSTALLING.md) for full setup, build, and installation instructions.

- **Go** `1.26+` — Wails v3 CLI is pinned in `tools.mod` via Go's `tool` directive so your main `go.mod` stays minimal and no global `wails3` install is required.
- **Node.js** — Version is pinned in `.node-version` for use with `fnm` (no global Node lock-in).
- **Task** (`task` CLI) — Optional if invoking tasks directly via `go tool -modfile=tools.mod wails3 task`.
- **macOS:** Xcode Command Line Tools for native builds.

## Common Commands

```sh
# Install frontend dependencies (using fnm-pinned Node)
fnm exec -- npm --prefix frontend install

# Run Go unit tests (build frontend first to run `go test ./...`)
go test ./internal/...

# Type-check Svelte + TypeScript
fnm exec -- npm --prefix frontend run check

# Run in development mode (live reload)
fnm exec -- go tool -modfile=tools.mod wails3 dev

# Build and package the macOS app bundle (bin/hangman.app)
fnm exec -- go tool -modfile=tools.mod wails3 task package

# Launch the packaged macOS app
open bin/hangman.app
```

> If you want `fnm` to switch Node versions automatically when entering this directory, add `eval "$(fnm env --use-on-cd)"` to your shell profile.

## Movie Catalog Schema

Only `id` and `title` are required per entry. Optional metadata fields (`year`, `difficulty`, `language`, `genres`, `director`, `cast`, `tagline`, `clues`, `education`, `tags`) are supported by the schema and Go loader for future clue and post-round educational modes.

## Disclaimer

Movie titles in `data/movies.json` are referenced solely for general trivia and guessing gameplay. All titles and trademarks belong to their respective owners, and this project is not affiliated with or endorsed by any film studio.

## License

This project is licensed under the [GNU General Public License v3.0](LICENSE).
