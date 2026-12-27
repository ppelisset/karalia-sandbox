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

func TestOutOfStock(t *testing.T) {
	if !OutOfStock(Item{Quantity: 0}) {
		t.Error("an item with no unit is out of stock")
	}
	if OutOfStock(Item{Quantity: 1}) {
		t.Error("an item with one unit is not out of stock")
	}
}
