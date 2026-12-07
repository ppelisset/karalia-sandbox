// Package inventory keeps track of items in stock.
package inventory

// Item is one product in stock.
type Item struct {
	ID       int64
	Name     string
	Quantity int
}
