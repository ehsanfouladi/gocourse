package basics

import "fmt"

func main() {
	// Simple itteration over a range
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
	// iterate over collection
	// numbers := []int{1, 2, 3, 4, 5, 6}

	// for index, value := range numbers {
	// 	fmt.Printf("Index: %d, Value: %d\n", index, value)
	// }

	// for i := 1; i <= 10; i++ {
	// 	if i%2 == 0 {
	// 		continue // continure the loop but sskip the rest of lines/statements
	// 	}
	// 	fmt.Println("Odd number:", i)
	// 	if i == 5 {
	// 		break //breaks out of loop
	// 	}
	// }
	// COOL PRACTICE
	// rows := 3
	// // Outer loop

	// for i := 1; i <= rows; i++ {
	// 	// inner loop for spaces before stars
	// 	for j := 1; j <= rows-i; j++ {
	// 		fmt.Print(" ")
	// 	}
	// 	// inner loop for stars
	// 	for k := 1; k <= 2*i-1; k++ {
	// 		fmt.Print("*")
	// 	}
	// 	fmt.Println() // move to next line
	// }
	// for i := 1; i < (rows/2)+1; i++ {
	// 	for j := 1; j <= ((2*rows)-1)/2-1; j++ {
	// 		fmt.Print(" ")
	// 	}
	// 	for k := 1; k <= (2*rows-1)/4-1; k++ {
	// 		fmt.Print("*")
	// 	}
	// 	fmt.Println()
	// }

	// using range

	// for i := range 10 {
	// 	i++
	// 	fmt.Println(i)
	// }
	// fmt.Println("We have a left off!")
}
