package inventory

// HasAtLeast reports whether at least n units of the item are available.
func HasAtLeast(it Item, n int) bool {
	return it.Quantity >= n
}
