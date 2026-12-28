package inventory

// CanShip reports whether at least n units of the item are available.
func CanShip(it Item, n int) bool {
	return it.Quantity >= n
}
