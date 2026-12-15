package ds

import "fmt"

var m map[string]Vertex

func UseMaps() {
	m = make(map[string]Vertex)
	m["labs"] = Vertex{100, 345}
	fmt.Println(m)
}
