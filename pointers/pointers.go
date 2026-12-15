// Package pointers do heavy shits
package pointers

import "fmt"

func UsePointers() {
	i, j := 42, 2701
	p := &i         // point to i
	fmt.Println(&p) // read memory address of pointer
	fmt.Println(*p) // read value of pointer
	*p = 21         // set value of i through the pointer
	fmt.Println(i)  // new value of i

	p = &j
	*p = *p / 37
	fmt.Println(j)
	fmt.Println(&p) // read memory address of pointer
}
