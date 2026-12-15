package main

import (
	"fmt"
	"time"

	"practice/conditions"
	"practice/ds"
	"practice/loop"
	"practice/pointers"
)

func main() {
	fmt.Println("hello")
	fmt.Println(loop.RunLoop())
	fmt.Println("===")
	fmt.Println(conditions.DoCompare(1, 5))
	fmt.Println(conditions.DoCompare(5, 1))
	fmt.Println(conditions.CheckLimit(3, 2, 10))
	fmt.Println(conditions.CheckLimit(3, 3, 20))

	fmt.Println(conditions.UseSwitch())

	fmt.Println(time.Now().Weekday())
	conditions.UseDefer()
	fmt.Println("===")
	pointers.UsePointers()
	fmt.Println("===")
	ds.UseVertex()
	ds.UserVertexPointer()
	fmt.Println("===")
	ds.UseVertexLiterals()
	fmt.Println("===")
	ds.UseArray()
	fmt.Println("===")
	ds.UseSlice()
	fmt.Println("===")
}
