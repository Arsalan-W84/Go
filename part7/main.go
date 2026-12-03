//ENUMS , STRUCTS AND INTERFACES

package main

import "math"


type Rectangle struct {
	height float64
	width float64
}
type Circle struct{
	radius float64
}

type Shape interface{
	Area() float64
	Perimeter() float64
}
func (r Rectangle)Perimeter() float64 {
	return 2.0*(r.height + r.width)
}
func (r Rectangle)Area() float64{
	return r.height * r.width
}
func (c Circle)Perimeter() float64 {
	return math.Pi*2*c.radius
}
func (c Circle) Area() float64{
	return math.Pi*c.radius*c.radius
}

func main() {

}