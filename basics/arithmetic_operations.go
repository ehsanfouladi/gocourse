package basics

import (
	"fmt"
	"math"
)

func main() {
	// variable declaration

	var a, b int = 10, 3
	var result int

	result = a + b
	fmt.Println("Addition: ", result)

	result = a - b
	fmt.Println("Subtraction: ", result)

	result = a * b
	fmt.Println("Multiplication: ", result)

	result = a / b
	fmt.Println("Devision: ", result)

	result = a % b
	fmt.Println("Remainder: ", result)

	const p float64 = 22 / 7.0
	fmt.Println("p: ", p)
	// overflow with signed int
	var maxInt int64 = 9223372036854775807
	fmt.Println(maxInt)

	maxInt = maxInt + 1
	fmt.Println(maxInt)

	// Overflow with unsigned int
	var umaxInt uint64 = 18446744073709551615
	fmt.Println(umaxInt)

	umaxInt = umaxInt + 1

	fmt.Println(umaxInt)
	// UNDERFLOW
	var smallFloat float64 = 1.0e-323
	fmt.Println(smallFloat)

	smallFloat = smallFloat / math.MaxFloat64

	fmt.Println(smallFloat)
}
