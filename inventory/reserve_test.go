package inventory

import "testing"

func TestReserve(t *testing.T) {
	for _, c := range []struct {
		name    string
		have, n int
		ok      bool
		left    int
	}{
		{name: "some units", have: 2, n: 1, ok: true, left: 1},
		{name: "all units", have: 2, n: 2, ok: true, left: 0},
		{name: "too many", have: 1, n: 2, ok: false, left: 1},
		{name: "zero", have: 1, n: 0, ok: false, left: 1},
		{name: "negative", have: 1, n: -1, ok: false, left: 1},
	} {
		it := Item{Quantity: c.have}
		err := Reserve(&it, c.n)
		if (err == nil) != c.ok || it.Quantity != c.left {
			t.Errorf("%s: err %v, quantity %d", c.name, err, it.Quantity)
		}
	}
}
