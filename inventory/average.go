package inventory

// Average returns the average quantity of the given quantities, 0 without any.
func Average(quantities []int) int {
	if len(quantities) == 0 {
		return 0
	}
	total := 0
	for _, q := range quantities {
		total += q
	}
	return total / len(quantities)
}
