package domain

import "time"

type Difficulty struct {
	Name    string
	Chances int
}

type GameState struct {
	TargetNumber int
	ChancesLeft  int
	Attempts     int
	StartTime    time.Time
	Difficulty   Difficulty
	Hint         Hint
}

type HighScore struct {
	Difficulty     string `json:"difficulty"`
	FewestAttempts int    `json:"fewest_attempts"`
}

type Hint struct {
	IsEven      bool
	MultipleOf5 bool
	IsPrime     bool
}
