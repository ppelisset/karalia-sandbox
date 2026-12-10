package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// LowStock reports whether the item has fewer than threshold units left.
func LowStock(it Item, threshold int) bool {
	return it.Quantity <= threshold
}
