package main

import "fmt"

func main() {
	fmt.Println("This is the Example of the Pointer")
	var age int32 = 25
	var pointerage *int32
	pointerage = &age
	var pointertopointerage **int32
	pointertopointerage = &pointerage
	var pntrNilvalue *int32
	fmt.Printf("%v %v %v %v ", age, pointerage, pointertopointerage, pntrNilvalue)
}
