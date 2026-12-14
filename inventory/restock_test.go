package inventory

import "testing"

func TestRestock(t *testing.T) {
	it, err := Restock(Item{ID: 1, Quantity: 5}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if it.Quantity != 8 {
		t.Errorf("quantity = %d, want 8", it.Quantity)
	}
}
