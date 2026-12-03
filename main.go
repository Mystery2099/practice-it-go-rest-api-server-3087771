package main

import "fmt"

type Dimension struct {
	length int
	width  int
	height int
}

func (d *Dimension) Area() int {
	d.height = 8
	return d.length * d.width
}

func (d Dimension) Volume() int {
	d.height = 6
	return d.length * d.width * d.height
}

func main() {
	d := Dimension{length: 10, width: 5, height: 6}
	fmt.Println(d.Area())
	fmt.Println(d)
	fmt.Println(d.Volume())
	fmt.Println(d)
}
