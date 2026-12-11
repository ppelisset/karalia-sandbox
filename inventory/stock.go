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

// Release gives back n units of the item.
func Release(it *Item, n int) {
	it.Quantity += n
}

// Available returns how many units of the item can still be reserved.
func Available(it Item) int {
	return it.Quantity
}

// Empty reports whether no unit of the item is left.
func Empty(it Item) bool {
	return it.Quantity == 0
}

// Full reports whether the item has at least max units.
func Full(it Item, max int) bool {
	return it.Quantity >= max
}
