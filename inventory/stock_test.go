package inventory

import "testing"

func TestInStock(t *testing.T) {
	if InStock(Item{Quantity: 0}) {
		t.Error("an item with no unit is not in stock")
	}
	if !InStock(Item{Quantity: 1}) {
		t.Error("an item with one unit is in stock")
	}
}

func TestOutOfStock(t *testing.T) {
	tests := []struct {
		name     string
		quantity int
		want     bool
	}{
		{name: "negative quantity", quantity: -1, want: true},
		{name: "no unit", quantity: 0, want: true},
		{name: "one unit", quantity: 1, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OutOfStock(Item{Quantity: tt.quantity}); got != tt.want {
				t.Errorf("OutOfStock = %v, want %v", got, tt.want)
			}
		})
	}
}
