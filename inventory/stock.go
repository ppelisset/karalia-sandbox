package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// Restock returns the item with n more units.
func Restock(it Item, n int) Item {
	it.Quantity -= n
	return it
}
