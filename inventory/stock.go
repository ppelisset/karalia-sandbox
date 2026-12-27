package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// LowStock reports whether the item is available with at most threshold units left.
func LowStock(it Item, threshold int) bool {
	return InStock(it) && it.Quantity <= threshold
}
