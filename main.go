package main

import (
	"fmt"
	"time"

	"practice/conditions"
	"practice/ds"
	"practice/loop"
)

func main() {
	a := 3
	switch a {
	case 1:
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
	case 2:
		//pointers.UsePointers()
		//ds.UseVertex()
		fmt.Println("==1==")
		//ds.UserVertexPointer()
		fmt.Println("==2==")
		//ds.UseVertexLiterals()
		fmt.Println("==3==")
		//ds.UseArray()
		fmt.Println("==4==")
		//ds.UseSlice()
		fmt.Println("==5==")
		//ds.UseSlicePointer()
		fmt.Println("==6==")
		//ds.UseSliceLiteral()
		fmt.Println("==7==")
		//ds.UseSliceLengthCapacity()
	case 3:
		fmt.Println("==1==")
		ds.UseMaps()
		fmt.Println("==2==")
		ds.UseMapLiterals()

	}
}
