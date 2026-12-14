package inventory

import "fmt"

// Restock adds n units of the item to its stock. n must not be negative.
func Restock(it Item, n int) (Item, error) {
	if n < 0 {
		return it, fmt.Errorf("restocking item %d: negative quantity %d", it.ID, n)
	}
	it.Quantity = +n
	return it, nil
}
