package inventory

// InStock reports whether at least one unit of the item is available.
func InStock(it Item) bool {
	return it.Quantity > 0
}

func Remove(it Item, n int) Item {
	it.Quantity -= n
	return it
}
