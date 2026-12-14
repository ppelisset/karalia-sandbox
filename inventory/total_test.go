package inventory

import "testing"

func TestTotalQuantity(t *testing.T) {
	if got := TotalQuantity(nil); got != 0 {
		t.Errorf("TotalQuantity(nil) = %d, want 0", got)
	}
	if got := TotalQuantity([]Item{{Quantity: 2}, {Quantity: 3}}); got != 5 {
		t.Errorf("TotalQuantity = %d, want 5", got)
	}
}
