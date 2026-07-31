package basics

import "fmt"

func main() {
	// if condition {
	// 	statement ( block of code)
	// }

	// age := 25
	// if age >= 18 {
	// 	fmt.Println("You are an adult")
	// }

	// if condition {
	// block of code
	// } else  if another condition{
	// another block of code
	// } else {
	// another block of code
	// }

	temperature := 25
	if temperature >= 30 {
		fmt.Println("it is hot outside")
	} else {
		fmt.Println("it is cool outside")
	}

	score := 95

	if score >= 90 {
		fmt.Println("Grade A")
	}
	if score >= 80 {
		fmt.Println("Grade B")
	}
	if score >= 70 {
		fmt.Println("Grade C")
	} else {
		fmt.Println("Grade D")
	}

	// if else => as soon as one condition passes it stops checking other conditions
	// if score >= 90 {
	// 	fmt.Println("Grade A")
	// } else if score >= 80 {
	// 	fmt.Println("Grade B")
	// } else if score >= 70 {
	// 	fmt.Println("Grade C")
	// } else {
	// 	fmt.Println("Grade D")
	// }
	// if condition 1 {
	//	code block
	//	 if condition 2 {
	//		 code block 2
	// 	}
	// }
	// num := 18
	// if num%2 == 0 {
	// 	if num%3 == 0 {
	// 		fmt.Println("the num is divisable by both 2 and 3")
	// 	} else {
	// 		fmt.Println("the num is divisiable by 2 not 3 ")
	// 	}
	// } else {
	// 	fmt.Println("the num is not divisiable by 2")

	// }

	// || OR
	// && AND
	num1 := 10
	num2 := 6
	if num1%2 == 0 || num2%2 == 0 {
		fmt.Printf("Ether %d of %d are even!\n", num1, num2)

	}

	if num1%2 == 0 && num2%2 == 0 {
		fmt.Printf("Both %d of %d are even!\n", num1, num2)

	}
}
