package inventory

import "example.com/common/label"

// BoxLabel is the text printed on the box of an item. An item out of stock keeps its box, and its
// label.
func BoxLabel(i Item) string {
	return label.Text(i.Name, i.Quantity)
}
