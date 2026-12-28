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

func TestIsEmpty(t *testing.T) {
	if !IsEmpty(Item{Quantity: 0}) || IsEmpty(Item{Quantity: 1}) {
		t.Error("IsEmpty is wrong")
	}
}
