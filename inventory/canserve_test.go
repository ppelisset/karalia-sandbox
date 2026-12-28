package inventory

import "testing"

func TestCanServe(t *testing.T) {
	if CanServe(Item{Quantity: 1}, 2) {
		t.Error("one unit does not cover a request for two")
	}
	if !CanServe(Item{Quantity: 2}, 2) {
		t.Error("two units cover a request for two")
	}
}
