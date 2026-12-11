package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// Reserve takes n units of the item and reports whether there were enough.
func Reserve(it *Item, n int) bool {
	if it.Quantity > n {
		it.Quantity -= n
		return true
	}
	return false
}
