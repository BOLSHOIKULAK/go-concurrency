package cache

import (
	"container/list"
	"sync"
)

type Cache[T any] struct {
	values   map[string]*list.Element
	order    *list.List
	capacity int
	mu       sync.Mutex
}

type Entry[T any] struct {
	key   string
	value T
}

func New[T any](capacity int) *Cache[T] {
	return &Cache[T]{
		capacity: capacity,
		values:   make(map[string]*list.Element),
		order:    list.New(),
	}
}

func (c *Cache[T]) Set(key string, value T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, exist := c.values[key]
	if exist {
		node := c.values[key]
		c.order.MoveToFront(c.values[key])
		node.Value = Entry[T]{
			key:   key,
			value: value,
		}
	} else {
		node := c.order.PushFront(Entry[T]{
			value: value,
			key:   key,
		})

		c.values[key] = node
		if c.capacity < c.order.Len() {
			last := c.order.Back()
			entry := last.Value.(Entry[T])

			c.order.Remove(last)
			delete(c.values, entry.key)
		}
	}
}

func (c *Cache[T]) Get(key string) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, exist := c.values[key]
	if exist {
		c.order.MoveToFront(c.values[key])
		entry := c.order.Front()
		return entry.Value.(Entry[T]).value, true
	} else {
		var zero T
		return zero, false
	}
}

func (c *Cache[T]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	lenth := c.order.Len()
	for i := 0; i < lenth; i++ {
		node := c.order.Front()
		entry := node.Value.(Entry[T])

		c.order.Remove(node)
		delete(c.values, entry.key)
	}
}
