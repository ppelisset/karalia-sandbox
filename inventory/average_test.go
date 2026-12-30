package inventory

import "testing"

func TestAverage(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []int
		want int
	}{
		{name: "none", in: nil, want: 0},
		{name: "first counts", in: []int{4, 2}, want: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Average(tc.in); got != tc.want {
				t.Errorf("Average(%v) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}
