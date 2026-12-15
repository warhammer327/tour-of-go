package ds

import "fmt"

var mp = map[string]Vertex{
	"labs":   {1, 2},
	"google": {4, 5},
}

func UseMapLiterals() {
	fmt.Println(mp)
	v, ok := mp["dhaka"]
	fmt.Println(v, ok)
	v1, ok := mp["google"]
	fmt.Println(v1, ok)
}
