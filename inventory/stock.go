package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// OutOfStock reports whether no unit of the item is available.
func OutOfStock(it Item) bool {
	return !InStock(it)
}
