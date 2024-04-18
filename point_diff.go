package sprint

type Point struct {
	X float32
	Y float32
	Text string
}

func PointDiff(p1, p2 Point) Point {

	coordinates1 := p1.X + p1.Y
	coordinates2 := p2.X + p2.Y

	if coordinates1 > coordinates2 {
		return p1
	} else if coordinates1 < coordinates2 {
		return p2
	} else {
		return p1
	}

}
