package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// Restock adds n units to the item and returns the new quantity.
func Restock(it *Item, n int) int {
	it.Quantity -= n
	return it.Quantity
}
