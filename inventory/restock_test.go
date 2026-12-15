package inventory

import "testing"

func TestRestock(t *testing.T) {
	if got := Restock(Item{Quantity: 2}, 3).Quantity; got != 5 {
		t.Errorf("Restock(2, 3) = %d, want 5", got)
	}
	if got := Restock(Item{Quantity: 2}, -5).Quantity; got != 0 {
		t.Errorf("Restock(2, -5) = %d, want 0", got)
	}
}
