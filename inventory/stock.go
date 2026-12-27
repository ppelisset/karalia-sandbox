package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// Empty tells whether the item has no unit left.
func Empty(it Item) bool {
	return it.Quantity <= 0
}
