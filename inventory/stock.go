package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// Remove takes n units out of the item, never below zero.
func Remove(it *Item, n int) {
	if it.Quantity > n {
		it.Quantity -= n
		return
	}
	it.Quantity = 0
}
