package inventory

import "testing"

func TestCanShip(t *testing.T) {
	if CanShip(Item{Quantity: 1}, 2) {
		t.Error("one unit does not cover a request for two")
	}
	if !CanShip(Item{Quantity: 2}, 2) {
		t.Error("two units cover a request for two")
	}
}
