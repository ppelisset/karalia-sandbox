package inventory

import "errors"

// Reserve takes n units of the item, refusing to go below zero.
func Reserve(it *Item, n int) error {
	if n <= 0 {
		return errors.New("inventory: quantity must be positive")
	}
	if it.Quantity < n {
		return errors.New("inventory: not enough units")
	}
	it.Quantity -= n
	return nil
}
