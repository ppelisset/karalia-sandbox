package inventory

import (
	"errors"
	"math"
)

// ErrInvalidQuantity is returned when a restock quantity is not positive.
var ErrInvalidQuantity = errors.New("restock quantity must be positive")

// ErrQuantityOverflow is returned when a restock would exceed the largest quantity.
var ErrQuantityOverflow = errors.New("restock would overflow the item quantity")

// Restock adds n units to the item. n must be positive and the new quantity must fit in an
// int; otherwise the item is left unchanged.
func Restock(it *Item, n int) error {
	if n <= 0 {
		return ErrInvalidQuantity
	}
	if it.Quantity > math.MaxInt-n {
		return ErrQuantityOverflow
	}
	it.Quantity += n
	return nil
}
