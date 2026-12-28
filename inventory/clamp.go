package inventory

// Clamp returns v bounded to the range [lo, hi]. It expects lo <= hi.
func Clamp(v, lo, hi int) int {
	return min(max(v, lo), hi)
}
