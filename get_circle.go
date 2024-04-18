package sprint


type Circle struct{
	Radius float32
	Diameter float32
	Area float32
	Perimeter float32
}

func GetCircle(r float32) Circle {
	//var result Circle
	pi := float32(3.14)
	radius := r
	diameter := 2*r
	area := pi*(r*r)
	derimeter := 2*pi*r

	



	return Circle{Radius: radius, Diameter: diameter, Area: area, Perimeter:  derimeter}

}