package inventory

import (
	"errors"
	"math"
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

func TestRestockOverflow(t *testing.T) {
	it := Item{Quantity: math.MaxInt - 1}
	if err := Restock(&it, 2); !errors.Is(err, ErrQuantityOverflow) || it.Quantity != math.MaxInt-1 {
		t.Fatalf("Restock overflow = %v, quantity %d", err, it.Quantity)
	}
	if err := Restock(&it, 1); err != nil || it.Quantity != math.MaxInt {
		t.Fatalf("Restock to MaxInt = %v, quantity %d", err, it.Quantity)
	}
}
