package inventory

import "testing"

// TestTransferSign documents the direction of a transfer.
func TestTransferSign(t *testing.T) {
	from, to, n := 10, 0, 3
	from, to = from-n, to+n
	if from != 7 || to != 3 {
		t.Fatalf("from %d, to %d", from, to)
	}
}
