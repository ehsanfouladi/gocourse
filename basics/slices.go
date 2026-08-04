package basics

import (
	"fmt"
	"slices"
)

func main() {

	// var sliceName[]ElementType

	var numbers []int //nil slice
	fmt.Println(numbers)

	// var numbers1 = []int{1, 2, 3}

	// numbers2 := []int{9, 8, 7}

	// slice := make([]int, 5)

	a := [5]int{1, 2, 3, 4, 5}

	slice2 := a[1:4] //starts at 1 ends at 3

	fmt.Println(slice2)

	slice2 = append(slice2, 6, 7)
	fmt.Println("slice2          ", slice2)

	sliceCopy := make([]int, len(slice2))
	copy(sliceCopy, slice2)
	fmt.Println("copy of slice 2 ", sliceCopy)

	for i, v := range slice2 {
		fmt.Println(i, v)
	}

	fmt.Println("Element at index 3 of slice2", slice2[3])

	// slice2[3] = 50
	// fmt.Println("Element at index 3 of slice2", slice2[3])

	if slices.Equal(slice2, sliceCopy) {
		fmt.Println("slice2 is equal to slice copy")
	} else {
		fmt.Println("slice2 is not equal to slice copy")
	}
	twoD := make([][]int, 3)
	for i := 0; i < 3; i++ {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := 0; j < innerLen; j++ {
			twoD[i][j] = j + i
		}
	}
	fmt.Println(twoD)

	slice3 := slice2[2:4]

	fmt.Println(slice3)
	fmt.Println("Capacity of slice3", cap(slice3))
	fmt.Println("Length of slice3", len(slice3))

}
