package sprint

import "fmt"

func ShiftBy(r rune, step int) rune {
	newPos := (int(r) + step)

return rune(newPos)

}

func main(){
	fmt.Print(ShiftBy('a', 4))
}