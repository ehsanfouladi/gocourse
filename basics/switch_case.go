package basics

import "fmt"

func main() {
	// Switch statement in go (switch, case, default)(fallthrough)
	// switch expressoion {
	// case value1:
	// 	code to be executed if expression equals value1
	//	fallthrough
	// case value2:
	// 	code to be executed if expression equals value2
	// case value3:
	// 	code to be executed if expression equals value3
	// case value4:
	// 	code to be executed if expression equals value4
	// default:
	// 	code to be executed if expression does not match any values
	// }

	// Switch statement in other languages (switch, case, break, default)
	// switch expressoion {
	// case value1:
	// 	code to be executed if expression equals value1
	// 		break;
	// case value2:
	// 	code to be executed if expression equals value2
	// 		break;
	// case value3:
	// 	code to be executed if expression equals value3
	// 		break;
	// case value4:
	// 	code to be executed if expression equals value4
	// 		break;
	// default:
	// 	code to be executed if expression does not match any values
	// 		break;
	// }

	// fruit := "pineapple"
	// switch fruit {
	// case "apple":
	// 	fmt.Println("It's an apple")
	// case "banana":
	// 	fmt.Println("It is a banana!")
	// default:
	// 	fmt.Println("Unknown fruit")
	// }

	// day := "Monday"

	// switch day {
	// case "Monday", "Tuseday", "wendsday", "Thursday", "Friday":
	// 	fmt.Println("It is a weekday")
	// case "Sunday", "Saturday":
	// 	fmt.Println("It is a weekend")
	// default:
	// 	fmt.Println("Invalid day")
	// }

	// number := 15

	// switch {
	// case number < 10:
	// 	fmt.Println("number is less than 10")
	// case number >= 10 && number < 20:
	// 	fmt.Println("number is between 10 and  19")
	// default:
	// 	fmt.Println("number is eather 20 or more")
	// }

	// num := 4
	// switch {
	// case num > 1:
	// 	fmt.Println("Greater than 1")
	// 	fallthrough
	// case num == 2:
	// 	fmt.Println("Number is 2")
	// default:
	// 	fmt.Println("Not 2")
	// }

	checkType(5)
	checkType(3.14)
	checkType("Hello")
	checkType(true)
}

func checkType(x interface{}) {
	switch x.(type) {
	case int:
		fmt.Println("It's an integer")
	case float64:
		fmt.Println("It's a float")
	case string:
		fmt.Println("It's string")
	default:
		fmt.Println("Unknown type")
	}
}
