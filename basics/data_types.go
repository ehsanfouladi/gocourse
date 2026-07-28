package basics

import f "fmt"

func main() {
	f.Println("Hello" + "world")
	f.Println("9 x 10 = ", 9*10)
	f.Println("180.18/2.0", 180.18/2.0)

	f.Println(true && false)
	f.Println(true || false)
	f.Println(!true)
}