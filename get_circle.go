package sprint


type Circle struct{
	Radius float32
	Diameter float32
	Area float32
	Perimeter float32
}

func GetCircle(r float32) Circle {
	var result Circle
	pi := float32(3.14)
	result.Radius := r
	result.Diameter := 2*r
	result.Area := pi*(r*r)
	result.Perimeter := 2*pi*r



	return result

}