// Package ds something something
package ds

import "fmt"

func UseArray() {
	var a [2]string
	a[0] = "hellow"
	a[1] = "world"
	fmt.Println(a[0], a[1])
	fmt.Println(a)

	primes := [6]int{2, 3, 5, 7}
	fmt.Println(primes)
}
