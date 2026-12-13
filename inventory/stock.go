package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// TotalUnits returns the number of units of all the items.
func TotalUnits(items []Item) int {
	total := 0
	for _, it := range items {
		total += it.Quantity
	}
	return total
}
