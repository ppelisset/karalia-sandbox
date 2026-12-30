package inventory

import "testing"

func TestSum(t *testing.T) {
	for _, tt := range []struct {
		in   []int
		want int
	}{{nil, 0}, {[]int{2}, 2}, {[]int{2, 3, -1}, 4}} {
		if got := Sum(tt.in); got != tt.want {
			t.Errorf("Sum(%v) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
