package inventory

// CanServe reports whether at least n units of the item are available.
func CanServe(it Item, n int) bool {
	return it.Quantity >= n
}
