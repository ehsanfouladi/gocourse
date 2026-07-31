package basics

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	source := rand.NewSource(time.Now().UnixNano())
	random := rand.New(source)
	//Generate random number between 1 and 100
	target := random.Intn(100) + 1

	// Welcome message
	fmt.Println("Wellcome to the guessing game")
	fmt.Println("I have chose a number between 1 and 100")
	fmt.Println("Can you guess the number?")
	var guess int
	for {
		fmt.Println("Your guess:")
		fmt.Scanln(&guess)
		// & specify the address of the variable.
		//  without it it just create a copy of the variable and stores the input in that copy

		// check if the guess is correct
		if guess == target {
			fmt.Println("Congrats. You guessed the correct number!!")
			break
		} else if guess < target {
			fmt.Println("Too low! Try guessign again!")
		} else {
			fmt.Println("Too high! Try guessing again!")
		}

	}
}
