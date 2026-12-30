package inventory

// Sum returns the sum of the given quantities, 0 for none.
func Sum(quantities []int) int {
	total := 0
	for _, q := range quantities {
		total += q
	}
	return total
}

// Total returns the sum of the quantities of the given items, 0 for none.
func Total(items []Item) int {
	total := 0
	for _, it := range items {
		total += it.Quantity
	}
	return total
}
