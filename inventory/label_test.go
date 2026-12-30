package inventory

import (
	"errors"
	"testing"
)

func TestLabel(t *testing.T) {
	for _, tc := range []struct {
		name string
		item Item
		want string
		err  error
	}{
		{name: "named", item: Item{ID: 1, Name: "mic"}, want: "mic"},
		{name: "no name", item: Item{ID: 1}, err: ErrNoName},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Label(tc.item)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("Label = %q, %v, want %q, %v", got, err, tc.want, tc.err)
			}
		})
	}
}
