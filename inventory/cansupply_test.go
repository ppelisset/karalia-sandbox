package inventory

import "testing"

func TestCanSupply(t *testing.T) {
	if CanSupply(Item{Quantity: 1}, 2) {
		t.Error("one unit does not cover a request for two")
	}
	if !CanSupply(Item{Quantity: 2}, 2) {
		t.Error("two units cover a request for two")
	}
}
