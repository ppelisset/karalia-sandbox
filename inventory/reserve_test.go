package inventory

import "testing"

func TestReserve(t *testing.T) {
	it := Item{Quantity: 2}
	if err := Reserve(&it, 1); err != nil || it.Quantity != 1 {
		t.Fatalf("Reserve 1 of 2: %v, quantity %d", err, it.Quantity)
	}
	if err := Reserve(&it, 2); err == nil || it.Quantity != 1 {
		t.Fatalf("Reserve 2 of 1: %v, quantity %d", err, it.Quantity)
	}
}
