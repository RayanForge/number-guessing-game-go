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

var difficulties = map[string]int{
	"easy":   10,
	"medium": 5,
	"hard":   3,
}

func main() {
	rand.Seed(time.Now().UnixNano())
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Number Guessing Game ===")
	for {
		playRound(reader)

		fmt.Print("\nPlay again? (y/n): ")
		again, _ := reader.ReadString('\n')
		again = strings.ToLower(strings.TrimSpace(again))
		if again != "y" && again != "yes" {
			fmt.Println("Thanks for playing!")
			break
		}
	}
}

func playRound(reader *bufio.Reader) {
	fmt.Println("\nI am thinking of a number between 1 and 100.")
	level := chooseDifficulty(reader)
	maxAttempts := difficulties[level]
	target := rand.Intn(100) + 1

	fmt.Printf("Great! You selected %s. You have %d chances.\n", level, maxAttempts)
	start := time.Now()

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		fmt.Printf("Attempt %d/%d - Enter your guess: ", attempt, maxAttempts)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)

		guess, err := strconv.Atoi(line)
		if err != nil || guess < 1 || guess > 100 {
			fmt.Println("Please enter a valid integer between 1 and 100.")
			attempt--
			continue
		}

		if guess == target {
			duration := time.Since(start).Round(time.Second)
			fmt.Printf("🎉 Correct! You guessed it in %d attempts (%s).\n", attempt, duration)
			return
		}

		if guess < target {
			fmt.Println("Too low! Try a higher number.")
		} else {
			fmt.Println("Too high! Try a lower number.")
		}
	}

	fmt.Printf("❌ Out of chances. The number was %d.\n", target)
}

func chooseDifficulty(reader *bufio.Reader) string {
	for {
		fmt.Print("Choose difficulty (easy/medium/hard): ")
		line, _ := reader.ReadString('\n')
		level := strings.ToLower(strings.TrimSpace(line))
		if _, ok := difficulties[level]; ok {
			return level
		}
		fmt.Println("Invalid difficulty. Please type easy, medium, or hard.")
	}
}
