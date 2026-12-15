// Package ds something something
package ds

import "fmt"

type Vertex struct {
	X int
	Y int
}

func UseVertex() {
	v := Vertex{1, 2}
	fmt.Println(v.X, v.Y)
}

func UserVertexPointer() {
	v := Vertex{1, 2}
	p := &v
	fmt.Println(p.X)
}
