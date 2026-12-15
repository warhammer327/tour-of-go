// Package ds something something
package ds

import "fmt"

func UseSlice() {
	primes := [6]int{2, 3, 5, 7, 11, 13}
	s := primes[1:4]
	fmt.Println(s)

	q := []int{2, 3, 5, 7, 11, 13}
	fmt.Println(q[1:4])
	fmt.Println(q[:2])
	fmt.Println(q[1:])
	fmt.Println(q[:])
}
