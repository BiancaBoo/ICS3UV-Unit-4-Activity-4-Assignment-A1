// Author: Bianca Boo
// Version: 1.0.0
// Date: 2025-12-10
// Fileoverview: This program uses a number guessing game.

package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {

	// random number between 1 and 10 using teacher style
	correct := rand.IntN(10) + 1

	var guess int = 0

	fmt.Println("Welcome to the Guessing Game!")
	fmt.Println("Guess a number between 1 and 10. Enter 0 to quit.")

	fmt.Print("Enter your guess: ")
	fmt.Scan(&guess)

	// while loop using for
	for guess != correct && guess != 0 {
		fmt.Println("Try again.")

		fmt.Print("Enter your guess: ")
		fmt.Scan(&guess)
	}

	if guess == correct {
		fmt.Println("Congratulations! You guessed the correct number:", guess)
	} else {
		fmt.Println("You quit the game.")
	}

}
