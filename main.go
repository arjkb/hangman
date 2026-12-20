package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"hangman/data"
	"hangman/internal/game"
	"hangman/internal/movie"
	"hangman/internal/service"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	store, err := movie.LoadJSONBytes(data.MoviesJSON)
	if err != nil {
		log.Fatalf("failed to load movie catalog: %v", err)
	}

	engine, err := game.NewEngine(store, game.DefaultConfig())
	if err != nil {
		log.Fatalf("failed to initialize game engine: %v", err)
	}

	gameService := service.NewGameService(engine)

	app := application.New(application.Options{
		Name:        "hangman",
		Description: "Movie Hangman — guess famous English-language movie titles.",
		Services: []application.Service{
			application.NewService(gameService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Movie Hangman",
		Width:            980,
		Height:           720,
		MinWidth:         760,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(13, 17, 23),
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 40,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
