package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

var highScores = map[string]int{
	"easy":   0,
	"medium": 0,
	"hard":   0,
}

func main() {
	rand.Seed(time.Now().UnixNano())
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("🎉 Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")
	fmt.Println("Try to guess it within the allowed number of chances.")

	for {
		// Ask difficulty
		difficulty, maxChances := getDifficulty(reader)

		// Start game
		playGame(difficulty, maxChances, reader)

		// Ask to play again
		fmt.Print("\nDo you want to play again? (y/n): ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(strings.ToLower(choice))
		if choice != "y" {
			fmt.Println("👋 Thanks for playing! Goodbye.")
			break
		}
	}
}

func getDifficulty(reader *bufio.Reader) (string, int) {
	fmt.Println("\nPlease select the difficulty level:")
	fmt.Println("1. Easy (10 chances)")
	fmt.Println("2. Medium (5 chances)")
	fmt.Println("3. Hard (3 chances)")
	fmt.Print("Enter your choice: ")

	for {
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Println("🟢 Easy selected! You have 10 chances.")
			return "easy", 10
		case "2":
			fmt.Println("🟠 Medium selected! You have 5 chances.")
			return "medium", 5
		case "3":
			fmt.Println("🔴 Hard selected! You have 3 chances.")
			return "hard", 3
		default:
			fmt.Print("Invalid choice. Please enter 1, 2, or 3: ")
		}
	}
}

func playGame(difficulty string, chances int, reader *bufio.Reader) {
	target := rand.Intn(100) + 1
	startTime := time.Now()
	attempts := 0

	for i := 0; i < chances; i++ {
		fmt.Printf("\nEnter your guess (%d/%d): ", i+1, chances)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		guess, err := strconv.Atoi(input)

		if err != nil || guess < 1 || guess > 100 {
			fmt.Println("❌ Invalid input! Enter a number between 1 and 100.")
			i--
			continue
		}

		attempts++

		if guess == target {
			elapsed := time.Since(startTime).Seconds()
			fmt.Printf("🎯 Congratulations! You guessed the correct number %d in %d attempts.\n", target, attempts)
			fmt.Printf("⏱️ Time taken: %.2f seconds.\n", elapsed)

			if highScores[difficulty] == 0 || attempts < highScores[difficulty] {
				highScores[difficulty] = attempts
				fmt.Println("🏆 New High Score for", strings.Title(difficulty), "level!")
			} else {
				fmt.Println("📈 High Score for", strings.Title(difficulty), "level is", highScores[difficulty], "attempts.")
			}
			return
		} else if guess < target {
			fmt.Println("Too low!")
		} else {
			fmt.Println("Too high!")
		}

		// Optional Hint
		if chances-i-1 == 1 {
			fmt.Println("💡 Hint: The number is divisible by", hintDivisor(target))
		}
	}

	fmt.Printf("❌ You've used all %d chances. The correct number was %d.\n", chances, target)
}

func hintDivisor(n int) int {
	for i := 2; i <= 10; i++ {
		if n%i == 0 {
			return i
		}
	}
	return 1
}
