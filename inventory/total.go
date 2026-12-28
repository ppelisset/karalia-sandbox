package inventory

// Total is the quantity of all items together.
func Total(items []Item) int {
	sum := 0
	for _, i := range items {
		sum += i.Quantity
	}
	return sum
}
