package inventory

import "errors"

// ErrInvalidQuantity is returned when a restock quantity is not positive.
var ErrInvalidQuantity = errors.New("restock quantity must be positive")

// Restock adds n units to the item. n must be positive.
func Restock(it *Item, n int) error {
	if n <= 0 {
		return ErrInvalidQuantity
	}
	it.Quantity += n
	return nil
}
