# Installing Movie Hangman

Movie Hangman is currently built and verified on **macOS** only. The `build/` directory also retains stock Wails v3 template scaffolding for Android, iOS, Linux, Windows, and Docker (referenced by `Taskfile.yml` / `build/Taskfile.yml`); those targets are unverified and not yet supported.

## 1. Prerequisites

- **Go 1.26 or newer** — The Wails v3 CLI is pinned in `tools.mod` / `tools.sum`, so you do not need to install `wails3` globally.
- **Node.js** (version pinned in `.node-version`) — Recommended via `fnm` so Node stays isolated per project:

  ```sh
  brew install fnm
  fnm install
  ```

  Alternatively, install the version listed in `.node-version` using another version manager such as `mise`, `nvm`, or `volta`.
- **macOS build tools** — Xcode Command Line Tools (or full Xcode):

  ```sh
  xcode-select --install
  ```

## 2. Install Dependencies

From the repository root, install the frontend dependencies using the pinned Node version:

```sh
fnm exec -- npm --prefix frontend install
```

Go dependencies (and the Wails v3 CLI tool in `tools.mod`) are downloaded automatically on first build or run.

## 3. Verify the Setup (Optional)

Run the Go unit tests and Svelte/TypeScript type check:

```sh
go test ./internal/...
fnm exec -- npm --prefix frontend run check
```

> Because `main.go` embeds `frontend/dist`, run `fnm exec -- npm --prefix frontend run build` before running `go test ./...` on a fresh clone.

## 4. Build and Package (macOS)

Build the production frontend, regenerate bindings if needed, compile the Go binary, and assemble an ad-hoc signed `bin/hangman.app` bundle:

```sh
fnm exec -- go tool -modfile=tools.mod wails3 task package
```

> On the first run, Go downloads the `wails3` CLI dependencies into your Go module cache. They are not added to your app binary or `go.mod`.

## 5. Run or Install the App

Launch directly from the build output:

```sh
open bin/hangman.app
```

To install it in your Applications folder:

```sh
cp -R bin/hangman.app /Applications/
```

## 6. Development Mode

To run with live reload while making changes:

```sh
fnm exec -- go tool -modfile=tools.mod wails3 dev
```

If you prefer `fnm` to switch Node versions automatically when you `cd` into this folder, add `eval "$(fnm env --use-on-cd)"` to your shell profile. You can then run `npm` and `go tool -modfile=tools.mod wails3 ...` directly without the `fnm exec --` prefix.
