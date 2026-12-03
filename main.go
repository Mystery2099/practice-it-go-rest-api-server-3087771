package main

import "fmt"

type Dimension struct {
	length int
	width  int
	height int
}

func (dimensions Dimension) Area() int {
	return dimensions.length * dimensions.width
}

func (dimensions Dimension) Volume() int {
	return dimensions.length * dimensions.width * dimensions.height
}

func main() {
	x, y := 5, 10
	n := &x
	fmt.Println(*n)
	*n = 50
	fmt.Println(x)

	t := &y
	*t = *t + 30
	fmt.Println(*t)
}
