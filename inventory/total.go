package inventory

// Sum returns the sum of the given quantities, 0 for none.
func Sum(quantities []int) int {
	total := 0
	for _, q := range quantities {
		total += q
	}
	return total
}
