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
	for quantity, want := range map[int]bool{-1: true, 0: true, 1: false} {
		if got := OutOfStock(Item{Quantity: quantity}); got != want {
			t.Errorf("OutOfStock with %d units = %v, want %v", quantity, got, want)
		}
	}
}
