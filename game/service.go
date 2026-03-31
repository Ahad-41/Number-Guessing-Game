package game

import (
	"fmt"
	"number-guessing-game/domain"
	"number-guessing-game/util"
	"time"
)

type service struct {
	state *domain.GameState
	repo  HighScoreRepository
}

func NewService(repo HighScoreRepository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) StartGame(difficulty domain.Difficulty) *domain.GameState {
	target := util.GenerateRandomNumber(1, 100)
	s.state = &domain.GameState{
		TargetNumber: target,
		ChancesLeft:  difficulty.Chances,
		Attempts:     0,
		StartTime:    time.Now(),
		Difficulty:   difficulty,
		Hint: domain.Hint{
			IsEven:      target%2 == 0,
			MultipleOf5: target%5 == 0,
			IsPrime:     util.IsPrime(target),
		},
	}
	return s.state
}

func (s *service) Guess(guess int) (bool, string) {
	s.state.Attempts++
	s.state.ChancesLeft--

	if guess == s.state.TargetNumber {
		return true, fmt.Sprintf("Congratulations! You guessed the correct number in %d attempts.", s.state.Attempts)
	}

	if s.state.ChancesLeft == 0 {
		return false, fmt.Sprintf("Game over! The correct number was %d.", s.state.TargetNumber)
	}

	if guess < s.state.TargetNumber {
		return false, fmt.Sprintf("Incorrect! The number is greater than %d.", guess)
	}

	return false, fmt.Sprintf("Incorrect! The number is less than %d.", guess)
}

func (s *service) GetHint() domain.Hint {
	return s.state.Hint
}

func (s *service) GetElapsedTime() time.Duration {
	return time.Since(s.state.StartTime)
}

func (s *service) GetGameState() *domain.GameState {
	return s.state
}

func (s *service) SaveHighScore() (bool, int, error) {
	currentScore, err := s.repo.Get(s.state.Difficulty.Name)
	if err != nil || s.state.Attempts < currentScore.FewestAttempts || currentScore.FewestAttempts == 0 {
		newScore := domain.HighScore{
			Difficulty:     s.state.Difficulty.Name,
			FewestAttempts: s.state.Attempts,
		}
		err := s.repo.Save(newScore)
		return true, s.state.Attempts, err
	}
	return false, currentScore.FewestAttempts, nil
}

func (s *service) GetHighScore(difficulty string) (int, error) {
	score, err := s.repo.Get(difficulty)
	if err != nil {
		return 0, err
	}
	return score.FewestAttempts, nil
}
