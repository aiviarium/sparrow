// Package lru is a cache that keeps the most recently used values within a
// total cost, such as a count of entries or a number of bytes.
package lru

import (
	"container/list"
	"sync"
)

// Cache keeps values by key. Each value costs what cost says, and the least
// recently used ones go once the total is over max. A value that costs more
// than max is not kept. The zero value is not usable; use New.
type Cache[V any] struct {
	max  int
	cost func(V) int

	mu    sync.Mutex
	total int
	order *list.List // of *entry[V], the most recent first
	byKey map[string]*list.Element
}

type entry[V any] struct {
	key string
	v   V
}

// New returns a cache of at most max in total cost.
func New[V any](max int, cost func(V) int) *Cache[V] {
	return &Cache[V]{max: max, cost: cost, order: list.New(), byKey: map[string]*list.Element{}}
}

// Get returns the value of a key and marks it the most recently used.
func (c *Cache[V]) Get(key string) (v V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.byKey[key]
	if e == nil {
		return v, false
	}
	c.order.MoveToFront(e)
	return e.Value.(*entry[V]).v, true
}

// Put keeps a value, unless the key is held or the value costs more than the
// cache holds.
func (c *Cache[V]) Put(key string, v V) {
	n := c.cost(v)
	if n > c.max {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.byKey[key]; e != nil {
		c.order.MoveToFront(e)
		return
	}
	c.byKey[key] = c.order.PushFront(&entry[V]{key, v})
	c.total += n
	for c.total > c.max {
		last := c.order.Back()
		old := last.Value.(*entry[V])
		c.order.Remove(last)
		delete(c.byKey, old.key)
		c.total -= c.cost(old.v)
	}
}
