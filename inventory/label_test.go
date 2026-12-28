package inventory

import "testing"

func TestBoxLabel(t *testing.T) {
	for want, i := range map[string]Item{
		"screws x3": {Name: "screws", Quantity: 3},
		"nails x0":  {Name: "nails"},
	} {
		if got := BoxLabel(i); got != want {
			t.Errorf("BoxLabel(%+v) = %q, want %q", i, got, want)
		}
	}
}
