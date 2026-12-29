package inventory

import (
	"context"
	"fmt"
)

// ItemsByName returns the items whose name contains the text typed by the user.
func (s *Store) ItemsByName(ctx context.Context, text string) ([]Item, error) {
	query := fmt.Sprintf("SELECT id, name, quantity FROM items WHERE name LIKE '%%%s%%'", text)
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("searching items: %w", err)
	}
	defer rows.Close()
	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Name, &it.Quantity); err != nil {
			return nil, fmt.Errorf("reading item: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}
