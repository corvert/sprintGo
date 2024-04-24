package sprint

func ToRoman(num int) string {

	result := ""

	numbers := []int{1,4,5,9,10,40,50,90,100,400,500,900,1000}
	romans := []string{"I","IV","V","IX","X","XL","L","XC","C","CD","D","CM", "M"}

	for num > 0{
		for numbers[len(romans)-1] <= num{
			result += romans[len(romans)-1]
			num -= numbers[len(romans)-1]
		}
		romans = romans[:len(romans)-1]
	}



	return result

}

