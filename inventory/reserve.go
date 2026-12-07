package inventory

import (
	"context"
	"errors"
	"fmt"
)

// ErrNotEnough is returned when an item has fewer units in stock than requested.
var ErrNotEnough = errors.New("not enough stock")

// Reserve takes n units of the item out of stock.
func (s *Store) Reserve(ctx context.Context, id int64, n int) error {
	it, err := s.ItemByID(ctx, id)
	if err != nil {
		return err
	}
	if n <= 0 || it.Quantity < n {
		return ErrNotEnough
	}
	_, err = s.db.Exec("UPDATE items SET quantity = ? WHERE id = ?", it.Quantity-n, id)
	if err != nil {
		return fmt.Errorf("reserving: %v", err)
	}
	return nil
}
