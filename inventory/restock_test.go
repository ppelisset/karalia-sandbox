package inventory

import (
	"errors"
	"testing"
)

func TestRestock(t *testing.T) {
	it := Item{Quantity: 2}
	if err := Restock(&it, 3); err != nil || it.Quantity != 5 {
		t.Fatalf("Restock(3) = %v, quantity %d", err, it.Quantity)
	}
	for _, n := range []int{0, -1} {
		if err := Restock(&it, n); !errors.Is(err, ErrInvalidQuantity) || it.Quantity != 5 {
			t.Errorf("Restock(%d) = %v, quantity %d", n, err, it.Quantity)
		}
	}
}
