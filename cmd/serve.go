package cmd

import (
	"number-guessing-game/game"
	"number-guessing-game/repo"
	"number-guessing-game/ui/cli"
	"os"
	"path/filepath"
)

func Serve() {
	// Initialize repo
	dataDir := "./data"
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		os.Mkdir(dataDir, 0755)
	}
	highScoreRepo := repo.NewHighScoreRepo(filepath.Join(dataDir, "highscores.json"))

	// Initialize service
	gameSvc := game.NewService(highScoreRepo)

	// Initialize UI handler
	uiHandler := cli.NewUIHandler(gameSvc)

	// Start game
	uiHandler.Start()
}
