package inventory

import "testing"

func TestLabel(t *testing.T) {
	if got := (Item{Name: "bolt", Quantity: 3}).Label(); got != "bolt (3)" {
		t.Errorf("Label() = %q", got)
	}
	if got := (Item{}).Label(); got != " (0)" {
		t.Errorf("empty Label() = %q", got)
	}
}
