package inventory

import "fmt"

// Restock returns the item with n more units in stock; n must be positive.
func Restock(it Item, n int) (Item, error) {
	if n <= 0 {
		return Item{}, fmt.Errorf("removing %d units of item %d: the quantity must be postive", n, it.ID)
	}
	it.Quantity += n
	return it, nil
}
