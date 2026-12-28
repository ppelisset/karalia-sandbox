package inventory

import "testing"

func TestTotal(t *testing.T) {
	if got := Total([]Item{{Quantity: 2}, {Quantity: 3}}); got != 5 {
		t.Errorf("Total = %d, want 5", got)
	}
}
