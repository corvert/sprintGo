package sprint

import "fmt"

type Point struct {
	X float32
	Y float32
	Text string
}

func PointText(p Point) Point {

	fmt.Printf("Text at (%f, %f)", p.X, p.X)

}