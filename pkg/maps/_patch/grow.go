package maps

// Grow validates the hint; interpreted maps have no in-place reserve primitive.
func Grow[M ~map[K]V, K comparable, V any](m M, n int) {
	if n < 0 {
		panic("maps: cannot grow by a negative count")
	}
	if m == nil && n > 0 {
		var k K
		var v V
		m[k] = v
	}
}
