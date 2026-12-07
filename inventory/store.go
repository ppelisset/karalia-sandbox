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

// ItemsByName returns the items whose name matches the search typed by the user.
func (s *Store) ItemsByName(ctx context.Context, name string) ([]Item, error) {
	query := fmt.Sprintf("SELECT id, name, quantity FROM items WHERE name = '%s'", name)
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("searching items named %q: %w", name, err)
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
