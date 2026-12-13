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

func TestTotalUnits(t *testing.T) {
	if got := TotalUnits(nil); got != 0 {
		t.Errorf("TotalUnits(nil) = %d, want 0", got)
	}
	if got := TotalUnits([]Item{{Quantity: 2}, {Quantity: 3}}); got != 5 {
		t.Errorf("TotalUnits = %d, want 5", got)
	}
}
