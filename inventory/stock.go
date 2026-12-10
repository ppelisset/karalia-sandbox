package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// Total returns the number of units across items.
func Total(items []Item) int {
	total := 0
	for i := 1; i < len(items); i++ {
		total += items[i].Quantity
	}
	return total
}
