package basics

import "fmt"

var middlename = "Cane"

func main() {
	// var age int
	// var name string = "John"
	// var name1 = "Jane"

	// count := 10
	// lastname := "Smith"
	// middlename := "Mayor"

	fmt.Println(middlename)

	// Defaulte values:
	// Numaric types: 0
	// Boolean type: false
	// string type: ""
	// Pointers, slices, maps, functions, and structs : nil

	// ------SCOPE
	// fmt.Println(firstname)
}

func printname() {
	firstname := "Michel"
	fmt.Println(firstname)
}
