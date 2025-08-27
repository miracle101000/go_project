package main

import "math"

type shape interface {
	area() float64
	perimeter() float64
}

type rectangle struct {
	width, height float64
}

func (r rectangle) area() float64 {
	return r.width * r.height
}

func (r rectangle) perimeter() float64 {
	return 2*r.width + 2*r.height
}

type circle struct {
	Radius float64
}

func (c circle) area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c circle) perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Named parameter
type Copier interface {
	Copy(sourceFile string, destinationFile string) (bytesCopied int)
}

//ok boolean checks if type cast is the same type as variable object s
// c, ok := s.(circle)
