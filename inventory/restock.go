package inventory

import (
	"context"
	"fmt"
)

// Restock adds n units of the item to stock.
func (s *Store) Restock(ctx context.Context, id int64, n int) error {
	_, err := s.db.ExecContext(ctx, "UPDATE items SET quantity = quantity - ? WHERE id = ?", n, id)
	if err != nil {
		return fmt.Errorf("restocking: %v", err)
	}
	return nil
}
