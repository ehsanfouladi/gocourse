package basics

import "fmt"

type EmployeeGoogle struct {
	FirstName string
	LastName  string
	Age       int
}

type EmployeeAmazon struct {
	FirstName  string
	MiddleName string
	LastName   string
	Age        int
}

func main() {
	// PasscalCase
	// Eg. CalcutateArea, UserInfo, NewHttpRequest
	// Structs, Interfaces, Enums

	// snake_case
	// Eg. user_id, first_name, http_request

	// UPPERCASE
	// CONSTANCES

	//mixedCase
	// Eg. javaScript, htmlDocument, isValid
	const MAXRETIRES = 5
	var employeeID = 1001
	fmt.Println("EmployeeID", employeeID)
}
