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
	dimensions := Dimension{10, 5, 6}
	fmt.Println("area:", dimensions.Area(), "volume:", dimensions.Volume())
}
