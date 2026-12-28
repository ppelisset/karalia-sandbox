package inventory

// Covers reports whether at least n units of the item are available.
func Covers(it Item, n int) bool {
	return it.Quantity >= n
}
