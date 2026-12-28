package inventory

import "testing"

func TestHasAtLeast(t *testing.T) {
	if HasAtLeast(Item{Quantity: 1}, 2) {
		t.Error("one unit does not cover a request for two")
	}
	if !HasAtLeast(Item{Quantity: 2}, 2) {
		t.Error("two units cover a request for two")
	}
}
