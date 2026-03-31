# 🎮 Number Guessing Game

A CLI-based number guessing game built with **Go**, following a clean **Domain-Driven Design (DDD)** and **Hexagonal Architecture** pattern.

Project Link: [https://roadmap.sh/projects/number-guessing-game](https://roadmap.sh/projects/number-guessing-game)

---

## ✨ Features

- 🎯 **Random Number Generation** — Computer picks a number between 1 and 100
- 🏆 **Three Difficulty Levels** — Easy (10 chances), Medium (5 chances), Hard (3 chances)
- 💡 **Hint System** — Type `hint` to get clues (Even/Odd, Multiple of 5, Prime)
- ⏱️ **Timer** — Tracks how long you take to guess the correct number
- 📊 **Persistent High Scores** — Best scores per difficulty saved in a local JSON file
- 🔁 **Play Again** — Keep playing without restarting the app

---

## 🏗️ Architecture

The project follows the same **DDD + Hexagonal Architecture** pattern used in production Go services:

```
Number Guessing Game/
├── cmd/           # Composition Root — Dependency Injection & app startup
│   └── serve.go
├── domain/        # Core business models (GameState, Difficulty, Hint, HighScore)
│   └── game.go
├── game/          # Business Logic Layer
│   ├── port.go    # Interfaces (Service & Repository ports)
│   └── service.go # Game logic implementation
├── repo/          # Data Persistence Adapter (JSON file)
│   └── highscore.go
├── ui/cli/        # Presentation Layer (CLI Adapter)
│   └── handler.go
├── util/          # Reusable helpers
│   └── random.go
├── data/          # Auto-generated — stores highscores.json
├── go.mod
└── main.go        # Entrypoint → calls cmd.Serve()
```

### Data Flow

```
main.go → cmd.Serve() → cli.UIHandler → game.Service → repo.HighScoreRepo → data/highscores.json
```

---

## 🚀 How to Run

### Prerequisites

- [Go 1.20+](https://go.dev/dl/) installed on your machine

### Steps

```bash
# 1. Clone the repository
git clone https://github.com/Ahad-41/Number-Guessing-Game.git

# 2. Navigate into the project directory
cd Number-Guessing-Game

# 3. Run the game
go run main.go
```

No external dependencies — the project uses only the Go standard library!

---

## 🎮 How to Play

```
========================================
Welcome to the Number Guessing Game!
I'm thinking of a number between 1 and 100.
========================================

Please select the difficulty level:
1. Easy (10 chances)
2. Medium (5 chances)
3. Hard (3 chances)

Enter your choice (1-3): 2

Great! You have selected the Medium difficulty level.
You have 5 chances to guess the correct number.
Let's start the game!

Enter your guess (or type 'hint' for a clue): hint
--- HINT ---
- The number is ODD.
- The number is NOT a prime number.
------------

Enter your guess (or type 'hint' for a clue): 50
Incorrect! The number is less than 50.

Enter your guess (or type 'hint' for a clue): 25
Congratulations! You guessed the correct number in 2 attempts.
Time taken: 15.3s
NEW HIGH SCORE for this difficulty: 2 attempts!
```

---