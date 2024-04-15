package sprint

func SortIntegerTable(table []int) []int {
	swapped := true
	j := 0
	var temp int

	for swapped {
		swapped = false
		j++
		for i := 0; i < len(table)-j; i++ {
			if table[i] > table[i+1] {
				temp = table[i]
				table[i] = table[i+1]
				table[i+1] = temp
				swapped = true
			}
		}
	}
	return table

}
