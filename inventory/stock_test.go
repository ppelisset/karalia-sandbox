package inventory

import "testing"

func TestInStock(t *testing.T) {
	if InStock(Item{Quantity: 0}) {
		t.Error("an item with no unit is not in stock")
	}
	if !InStock(Item{Quantity: 1}) {
		t.Error("an item with one unit is in stock")
	}
}

func TestLowStock(t *testing.T) {
	if !LowStock(Item{Quantity: 1}, 5) {
		t.Error("one unit is below a threshold of five")
	}
}
