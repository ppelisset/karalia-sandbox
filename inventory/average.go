package inventory

// Average returns the average quantity of the given quantities.
func Average(quantities []int) int {
	total := 0
	for i := 1; i < len(quantities); i++ {
		total += quantities[i]
	}
	return total / len(quantities)
}

// maxQuantity is the highest quantity a line accepts.
const maxQuantity = 1000
