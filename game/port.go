package game

import (
	"number-guessing-game/domain"
	"time"
)

type Service interface {
	StartGame(difficulty domain.Difficulty) *domain.GameState
	Guess(guess int) (bool, string)
	GetHint() domain.Hint
	GetElapsedTime() time.Duration
	GetGameState() *domain.GameState
	SaveHighScore() (bool, int, error)
	GetHighScore(difficulty string) (int, error)
}

type HighScoreRepository interface {
	Save(score domain.HighScore) error
	Get(difficulty string) (domain.HighScore, error)
}
