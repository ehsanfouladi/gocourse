package basics

import (
	"fmt"
	"maps"
)

func main() {

	// var  mapVariable map[keyType]valueType
	// mapVarriable = make(map[keyType]valueType)

	// using a Map Literal
	// mapVariable = map[keyType]valueType{
	// 	key1: value1,
	// 	key2: value2
	// }

	myMap := make(map[string]int)

	fmt.Println(myMap)

	myMap["key1"] = 9
	myMap["code"] = 18
	fmt.Println(myMap)
	fmt.Println(myMap["code"])
	fmt.Println(myMap["cod"]) // initial value will return here 0

	myMap["code"] = 21
	fmt.Println(myMap)

	delete(myMap, "key1")
	fmt.Println(myMap)

	myMap["key2"] = 5
	myMap["key3"] = 6
	myMap["key4"] = 7
	myMap["key5"] = 8
	fmt.Println(myMap)

	// clear(myMap)
	fmt.Println(myMap)

	// value, ok := myMap["key2"]
	// fmt.Println(value)
	// fmt.Println(ok)

	_, ok := myMap["key2"]
	fmt.Println("Is a value assosiated with key2:", ok)

	myMap2 := map[string]int{"a": 1, "b": 2}
	fmt.Println(myMap2)

	myMap3 := map[string]int{"a": 1, "b": 2}

	if maps.Equal(myMap, myMap2) {
		fmt.Println("myMap and myMap2 are equal")
	}

	if maps.Equal(myMap3, myMap2) {
		fmt.Println("myMap3 and myMap2 are equal")
	}

	for k, v := range myMap2 {
		fmt.Println(k, v)
	}

	for _, v := range myMap2 {
		fmt.Println(v)
	}

	var myMap4 map[string]string

	if myMap4 == nil {
		fmt.Println("the map is initialized to nil value")
	}

	val := myMap4["key"]

	fmt.Println(val)

	// myMap4["name"] = "Ehsan"  ==>error
	// fmt.Println(myMap4)

	myMap4 = make(map[string]string)
	myMap4["name"] = "Ehsan"
	fmt.Println(myMap4)

	fmt.Println("myMap length is:", len(myMap))

	myMap5 := make(map[string]map[string]string)

	myMap5["map1"] = myMap4
	fmt.Println(myMap5)

}
