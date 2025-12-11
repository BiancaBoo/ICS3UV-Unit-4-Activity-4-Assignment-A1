/**
 * @author Bianca Boo
 * @version 1.0.0
 * @date 2025-12-10
 * @fileoverview This program uses a number guessing game.
 */

console.log("Welcome to the Guessing Game!");
console.log("Guess a number between 1 and 10. Enter 0 to quit.");

// random number between 1 and 10
let correctNumber: number = Math.floor(Math.random() * 10) + 1;

let guess: number = Number(prompt("Enter your guess: "));

// while loop
while (guess != correctNumber && guess != 0) {

  console.log("Try again.");

  guess = Number(prompt("Enter your guess: "));
}

// after loop ends
if (guess == correctNumber) {
  console.log("Congratulations! You guessed the correct number: " + guess);
}
else {
  console.log("You quit the game.");
}