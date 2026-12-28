package inventory

// CanSupply reports whether at least n units of the item are available.
func CanSupply(it Item, n int) bool {
	return it.Quantity >= n
}
