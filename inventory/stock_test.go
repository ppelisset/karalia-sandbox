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

func TestEmpty(t *testing.T) {
	if !Empty(Item{}) || Empty(Item{Quantity: 1}) {
		t.Error("only an item with no unit is empty")
	}
}
