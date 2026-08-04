package basics

import "fmt"

func main() {

	// var arrayName [size]elementType

	// var numbers [5]int
	// fmt.Println(numbers)

	// numbers[4] = 20
	// fmt.Println(numbers)

	// numbers[0] = 9
	// fmt.Println(numbers)

	// fruits := [4]string{"Apple", "Banana", "Orange", "Grapes"}
	// fmt.Println("fruit array:", fruits)

	// fmt.Println("Third element:", fruits[2])

	// originalArray := [3]int{1, 2, 3}
	// copiedArray := originalArray

	// copiedArray[0] = 100
	// fmt.Println("Original array:", originalArray)
	// fmt.Println("Copied array:", copiedArray)

	// for i := 0; i < len(numbers); i++ {
	// 	fmt.Println("Element at index, ", i, ":", numbers[i])
	// }

	// for index, value := range numbers {
	// 	fmt.Printf("Index:%d, Value: %d\n", index, value)
	// }

	// for _, v := range numbers {
	// 	fmt.Println("Value:", v)
	// }
	// // underscore is blank identifier, used to store unused values
	// a, _ := someFunction()
	// fmt.Println(a)
	// // fmt.Println(b)

	// // Comparing Arrays
	// array1 := [3]int{1, 2, 3}
	// array2 := [3]int{10, 2, 3}

	// fmt.Println("array1 is equal to array2", array1 == array2)

	// var matrix [3][3]int = [3][3]int{
	// 	{1, 2, 3},
	// 	{4, 5, 6},
	// 	{7, 8, 9},
	// }
	// fmt.Println("matrix", matrix)

	originalArray := [3]int{1, 2, 3}
	var copiedArray *[3]int //pointer: points to an address which holds an array with 3 ints.

	copiedArray = &originalArray // the address of the original array
	copiedArray[0] = 100

	fmt.Println("Original array:", originalArray)
	// fmt.Println("Copied array:", *copiedArray)

}

func someFunction() (int, int) {
	return 1, 2
}
