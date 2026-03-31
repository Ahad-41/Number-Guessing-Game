package repo

import (
	"encoding/json"
	"number-guessing-game/domain"
	"os"
	"sync"
)

type highScoreRepo struct {
	mu       sync.RWMutex
	filePath string
}

func NewHighScoreRepo(filePath string) *highScoreRepo {
	return &highScoreRepo{
		filePath: filePath,
	}
}

func (r *highScoreRepo) loadAll() (map[string]domain.HighScore, error) {
	if _, err := os.Stat(r.filePath); os.IsNotExist(err) {
		return make(map[string]domain.HighScore), nil
	}

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, err
	}

	var scores map[string]domain.HighScore
	err = json.Unmarshal(data, &scores)
	if err != nil {
		return nil, err
	}

	return scores, nil
}

func (r *highScoreRepo) Save(score domain.HighScore) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	scores, err := r.loadAll()
	if err != nil {
		scores = make(map[string]domain.HighScore)
	}

	scores[score.Difficulty] = score

	data, err := json.MarshalIndent(scores, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

func (r *highScoreRepo) Get(difficulty string) (domain.HighScore, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	scores, err := r.loadAll()
	if err != nil {
		return domain.HighScore{}, err
	}

	score, ok := scores[difficulty]
	if !ok {
		return domain.HighScore{Difficulty: difficulty, FewestAttempts: 0}, nil
	}

	return score, nil
}
