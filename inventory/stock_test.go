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
	for _, tc := range []struct {
		quantity, threshold int
		want                bool
	}{
		{0, 5, false},
		{1, 5, true},
		{5, 5, true},
		{6, 5, false},
	} {
		if got := LowStock(Item{Quantity: tc.quantity}, tc.threshold); got != tc.want {
			t.Errorf("LowStock(%d, %d) = %v, want %v", tc.quantity, tc.threshold, got, tc.want)
		}
	}
}
