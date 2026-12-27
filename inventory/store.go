package inventory

import (
	"context"
	"database/sql"
	"fmt"
)

// Store reads items from a SQL database.
type Store struct {
	db *sql.DB
}

// NewStore returns a Store backed by db.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// ItemByID returns the item with the given id.
func (s *Store) ItemByID(ctx context.Context, id int64) (Item, error) {
	var it Item
	row := s.db.QueryRowContext(ctx, "SELECT id, name, quantity FROM items WHERE id = ?", id)
	if err := row.Scan(&it.ID, &it.Name, &it.Quantity); err != nil {
		return Item{}, fmt.Errorf("loading item %d: %w", id, err)
	}
	return it, nil
}

// ItemsByName returns the items whose name is name, as typed by the user in the search form.
func (s *Store) ItemsByName(ctx context.Context, name string) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf("SELECT id, name, quantity FROM items WHERE name = '%s'", name))
	if err != nil {
		return nil, fmt.Errorf("searching items: %w", err)
	}
	defer rows.Close()
	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Name, &it.Quantity); err != nil {
			return nil, fmt.Errorf("reading an item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading items: %w", err)
	}
	return items, nil
}
