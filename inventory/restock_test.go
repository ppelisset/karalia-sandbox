package inventory

import "testing"

func TestRestock(t *testing.T) {
	got, err := Restock(Item{ID: 1, Name: "mic", Quantity: 2}, 3)
	if err != nil || got != (Item{ID: 1, Name: "mic", Quantity: 5}) {
		t.Fatalf("Restock = %+v, %v", got, err)
	}
	for _, n := range []int{0, -1} {
		if got, err := Restock(Item{ID: 1, Quantity: 2}, n); err == nil || got != (Item{}) {
			t.Errorf("Restock(%d) = %+v, %v, want an error", n, got, err)
		}
	}
}
