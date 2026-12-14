package inventory

// Empty reports whether no item has any unit.
func Empty(items []Item) bool {
	for _, it := range items {
		if it.Quantity > 0 {
			return false
		}
	}
	return true
}
