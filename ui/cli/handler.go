package cli

import (
	"bufio"
	"fmt"
	"number-guessing-game/domain"
	"number-guessing-game/game"
	"os"
	"strconv"
	"strings"
	"time"
)

type UIHandler struct {
	gameSvc game.Service
	scanner *bufio.Scanner
}

func NewUIHandler(gameSvc game.Service) *UIHandler {
	return &UIHandler{
		gameSvc: gameSvc,
		scanner: bufio.NewScanner(os.Stdin),
	}
}

func (h *UIHandler) Start() {
	for {
		h.welcome()
		difficulty := h.selectDifficulty()
		h.playRound(difficulty)

		if !h.askToPlayAgain() {
			fmt.Println("Thanks for playing! Goodbye.")
			break
		}
	}
}

func (h *UIHandler) welcome() {
	fmt.Println("\n========================================")
	fmt.Println("Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")
	fmt.Println("========================================")
}

func (h *UIHandler) selectDifficulty() domain.Difficulty {
	fmt.Println("Please select the difficulty level:")
	fmt.Println("1. Easy (10 chances)")
	fmt.Println("2. Medium (5 chances)")
	fmt.Println("3. Hard (3 chances)")

	for {
		fmt.Print("\nEnter your choice (1-3): ")
		h.scanner.Scan()
		choice := strings.TrimSpace(h.scanner.Text())

		switch choice {
		case "1":
			fmt.Println("\nGreat! You have selected the Easy difficulty level.")
			return domain.Difficulty{Name: "Easy", Chances: 10}
		case "2":
			fmt.Println("\nGreat! You have selected the Medium difficulty level.")
			return domain.Difficulty{Name: "Medium", Chances: 5}
		case "3":
			fmt.Println("\nGreat! You have selected the Hard difficulty level.")
			return domain.Difficulty{Name: "Hard", Chances: 3}
		default:
			fmt.Println("Invalid choice. Please enter 1, 2, or 3.")
		}
	}
}

func (h *UIHandler) playRound(difficulty domain.Difficulty) {
	h.gameSvc.StartGame(difficulty)
	fmt.Printf("You have %d chances to guess the correct number.\n", difficulty.Chances)
	fmt.Println("Let's start the game!")

	for {
		state := h.gameSvc.GetGameState()
		if state.ChancesLeft == 0 {
			break
		}

		fmt.Printf("\nEnter your guess (or type 'hint' for a clue): ")
		h.scanner.Scan()
		input := strings.TrimSpace(h.scanner.Text())

		if strings.ToLower(input) == "hint" {
			h.provideHint()
			continue
		}

		guess, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}

		won, message := h.gameSvc.Guess(guess)
		fmt.Println(message)

		if won {
			h.handleWin()
			return
		}
	}

	fmt.Println("\nBetter luck next time!")
}

func (h *UIHandler) provideHint() {
	hint := h.gameSvc.GetHint()
	fmt.Println("--- HINT ---")
	if hint.IsEven {
		fmt.Println("- The number is EVEN.")
	} else {
		fmt.Println("- The number is ODD.")
	}
	if hint.MultipleOf5 {
		fmt.Println("- The number is a multiple of 5.")
	}
	if hint.IsPrime {
		fmt.Println("- The number is a PRIME number.")
	} else {
		fmt.Println("- The number is NOT a prime number.")
	}
	fmt.Println("------------")
}

func (h *UIHandler) handleWin() {
	elapsed := h.gameSvc.GetElapsedTime()
	fmt.Printf("Time taken: %s\n", elapsed.Round(100*time.Millisecond))

	isNewHigh, bestScore, err := h.gameSvc.SaveHighScore()
	if err == nil {
		if isNewHigh {
			fmt.Printf("NEW HIGH SCORE for this difficulty: %d attempts!\n", bestScore)
		} else {
			fmt.Printf("Current high score for this difficulty: %d attempts.\n", bestScore)
		}
	}
}

func (h *UIHandler) askToPlayAgain() bool {
	for {
		fmt.Print("\nDo you want to play again? (y/n): ")
		h.scanner.Scan()
		input := strings.ToLower(strings.TrimSpace(h.scanner.Text()))
		if input == "y" || input == "yes" {
			return true
		}
		if input == "n" || input == "no" {
			return false
		}
		fmt.Println("Please enter 'y' or 'n'.")
	}
}
