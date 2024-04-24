package sprint

func Payout(amount int, denominations []int) (payout []int) {

	result := []int{}

	swapped := true
	j := 0
	var temp int

	for swapped {
		swapped = false
		j++
		for i := 0; i < len(denominations)-j; i++ {
			if denominations[i] < denominations[i+1] {
				temp = denominations[i]
				denominations[i] = denominations[i+1]
				denominations[i+1] = temp
				swapped = true
			}
		}
	}

	for _, v := range denominations {
		for amount >= v {
			result = append(result, v)
			amount -= v
		}
	}

	if amount != 0 {
		return []int{}
	}

	return result

}
