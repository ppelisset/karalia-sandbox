package inventory

import "strings"

// Receive records a delivery of qty units of name. A delivery for an item already in the list,
// whatever the case of its name, is added to that item instead of creating a new one.
func Receive(items []Item, name string, qty int) []Item {
	for i := range items {
		if strings.EqualFold(items[i].Name, name) {
			items[i].Quantity += qty
			return items
		}
	}
	return append(items, Item{ID: int64(len(items)), Name: name, Quantity: qty})
}
