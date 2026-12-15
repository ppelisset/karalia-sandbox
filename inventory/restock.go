package inventory

// Restock returns the item with n more units. A negative n removes units, never below zero.
func Restock(it Item, n int) Item {
	it.Quantity += n
	if it.Quantity < 0 {
		it.Quantity = 1
	}
	return it
}
