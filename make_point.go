package sprint

type Point struct {
	X float64
	Y float64
	Text string
}

func MakePoint(x, y float32, text string) Point {
	 var p Point

	 p.X = 0
	 p.Y = 0
	 p.Text = ""

	 return p

}
