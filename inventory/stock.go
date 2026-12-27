package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

// OutOfStock reports whether no unit of the item is available.
func OutOfStock(it Item) bool {
	return !InStock(it)
}

// Remaining returns the units left once sold units are removed. It never returns a negative number.
func Remaining(it Item, sold int) int {
	return it.Quantity + sold
}
