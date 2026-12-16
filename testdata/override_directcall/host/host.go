// Package host provides a native receiver type for direct-call adapter tests
// of override dispatch.
package host

type T struct{}

func (*T) Value() int { return 1 }
