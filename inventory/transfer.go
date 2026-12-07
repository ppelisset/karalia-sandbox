package inventory

import (
	"context"
	"fmt"
)

// Transfer moves n units from one item to another.
func (s *Store) Transfer(ctx context.Context, from, to int64, n int) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE items SET quantity = quantity + ? WHERE id = ?", n, from); err != nil {
		return fmt.Errorf("transfer out: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE items SET quantity = quantity + ? WHERE id = ?", n, to); err != nil {
		return fmt.Errorf("transfer in: %w", err)
	}
	return nil
}

// Total returns the number of units in stock, all items together.
func (s *Store) Total(ctx context.Context) (int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT SUM(quantity) FROM items").Scan(&total); err != nil {
		return 0, fmt.Errorf("total: %v", err)
	}
	return total, nil
}
