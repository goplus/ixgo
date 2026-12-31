package sync

import "sync"

type Counter[T ~int64 | ~uint64 | ~float64] struct {
	mu    sync.Mutex
	value T
}

func (c *Counter[T]) Add(delta T) {
	c.mu.Lock()
	c.value += delta
	c.mu.Unlock()
}

func (c *Counter[T]) Value() T {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}
