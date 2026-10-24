package cache_test

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	cache "school21/ap1-go-t02/src/ex04"
)

func assertCacheValue[T comparable](t *testing.T, c *cache.Cache[T], key string, want T, wantFound bool) {
	t.Helper()
	value, found := c.Get(key)
	if value != want || found != wantFound {
		t.Fatalf("Get(%q) = (%v, %t), want (%v, %t)", key, value, found, want, wantFound)
	}
}

func TestNewCacheIsEmpty(t *testing.T) {
	c := cache.New[int](3)
	assertCacheValue(t, c, "missing", 0, false)
}

func TestCacheKeepsEntriesAtCapacity(t *testing.T) {
	c := cache.New[int](3)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)

	assertCacheValue(t, c, "a", 1, true)
	assertCacheValue(t, c, "b", 2, true)
	assertCacheValue(t, c, "c", 3, true)
}

func TestCacheEvictsLeastRecentlyUsed(t *testing.T) {
	c := cache.New[int](3)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)

	// Reading a makes b the least recently used entry.
	assertCacheValue(t, c, "a", 1, true)
	c.Set("d", 4)

	assertCacheValue(t, c, "b", 0, false)
	assertCacheValue(t, c, "a", 1, true)
	assertCacheValue(t, c, "c", 3, true)
	assertCacheValue(t, c, "d", 4, true)
}

func TestCacheEvictsWhenCapacityExceeded(t *testing.T) {
	for _, capacity := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("capacity_%d", capacity), func(t *testing.T) {
			c := cache.New[int](capacity)
			for i := 0; i < capacity+2; i++ {
				c.Set(fmt.Sprintf("key%d", i), i+1)
			}

			for i := 0; i < capacity+2; i++ {
				key := fmt.Sprintf("key%d", i)
				if i < 2 {
					assertCacheValue(t, c, key, 0, false)
				} else {
					assertCacheValue(t, c, key, i+1, true)
				}
			}
		})
	}
}

func TestCacheUsesRecencyNotFrequency(t *testing.T) {
	c := cache.New[int](2)
	c.Set("a", 1)
	c.Set("b", 2)
	for i := 0; i < 5; i++ {
		assertCacheValue(t, c, "a", 1, true)
	}
	assertCacheValue(t, c, "b", 2, true)
	c.Set("c", 3)

	// a was read more often, but b was read more recently.
	assertCacheValue(t, c, "a", 0, false)
	assertCacheValue(t, c, "b", 2, true)
	assertCacheValue(t, c, "c", 3, true)
}

func TestCacheSetUpdatesExistingValueAndRecency(t *testing.T) {
	c := cache.New[int](2)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("a", 10)
	c.Set("c", 3)

	assertCacheValue(t, c, "a", 10, true)
	assertCacheValue(t, c, "b", 0, false)
	assertCacheValue(t, c, "c", 3, true)
}

func TestCacheRepeatedSetDoesNotConsumeCapacity(t *testing.T) {
	c := cache.New[int](2)
	for i := 0; i < 10; i++ {
		c.Set("a", i)
	}
	c.Set("b", 20)

	assertCacheValue(t, c, "a", 9, true)
	assertCacheValue(t, c, "b", 20, true)
}

func TestCacheZeroValues(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		c := cache.New[int](1)
		c.Set("zero", 0)
		assertCacheValue(t, c, "zero", 0, true)
		assertCacheValue(t, c, "missing", 0, false)
	})
	t.Run("string", func(t *testing.T) {
		c := cache.New[string](1)
		c.Set("empty", "")
		assertCacheValue(t, c, "empty", "", true)
		assertCacheValue(t, c, "missing", "", false)
	})
	t.Run("bool", func(t *testing.T) {
		c := cache.New[bool](1)
		c.Set("false", false)
		assertCacheValue(t, c, "false", false, true)
		assertCacheValue(t, c, "missing", false, false)
	})
	t.Run("nil_pointer", func(t *testing.T) {
		c := cache.New[*int](1)
		c.Set("nil", nil)
		assertCacheValue(t, c, "nil", nil, true)
		assertCacheValue(t, c, "missing", nil, false)
	})
}

func TestCacheSupportsStructAndSliceValues(t *testing.T) {
	t.Run("struct", func(t *testing.T) {
		type patient struct {
			name string
			age  int
		}
		c := cache.New[patient](1)
		want := patient{name: "Alex", age: 25}
		c.Set("patient", want)
		assertCacheValue(t, c, "patient", want, true)
		assertCacheValue(t, c, "missing", patient{}, false)
	})
	t.Run("slice", func(t *testing.T) {
		c := cache.New[[]int](1)
		want := []int{1, 2, 3}
		c.Set("numbers", want)
		value, found := c.Get("numbers")
		if !found || !slices.Equal(value, want) {
			t.Fatalf("Get(numbers) = (%v, %t), want (%v, true)", value, found, want)
		}
		value, found = c.Get("missing")
		if value != nil || found {
			t.Fatalf("Get(missing) = (%v, %t), want (nil, false)", value, found)
		}
	})
}

func TestCacheClear(t *testing.T) {
	for _, count := range []int{0, 1, 4, 5} {
		t.Run(fmt.Sprintf("entries_%d", count), func(t *testing.T) {
			c := cache.New[int](5)
			for i := 0; i < count; i++ {
				c.Set(fmt.Sprintf("key%d", i), i+1)
			}
			c.Clear()
			for i := 0; i < count; i++ {
				assertCacheValue(t, c, fmt.Sprintf("key%d", i), 0, false)
			}
			// Clearing an already empty cache must also be safe.
			c.Clear()
			assertCacheValue(t, c, "missing", 0, false)
		})
	}
}

func TestCacheReuseAfterClearPreservesCapacity(t *testing.T) {
	c := cache.New[int](2)
	c.Set("old", 99)
	c.Clear()
	c.Set("a", 1)
	c.Set("b", 2)
	assertCacheValue(t, c, "a", 1, true)
	assertCacheValue(t, c, "b", 2, true)
	c.Set("c", 3)
	assertCacheValue(t, c, "a", 0, false)
	assertCacheValue(t, c, "b", 2, true)
	assertCacheValue(t, c, "c", 3, true)
}

func TestCacheZeroCapacityDoesNotStoreEntries(t *testing.T) {
	c := cache.New[int](0)
	c.Set("a", 1)
	c.Set("b", 2)
	assertCacheValue(t, c, "a", 0, false)
	assertCacheValue(t, c, "b", 0, false)
	c.Clear()
}

func TestCachesAreIndependent(t *testing.T) {
	first := cache.New[int](1)
	second := cache.New[int](1)
	first.Set("key", 1)
	second.Set("key", 2)
	first.Clear()
	assertCacheValue(t, first, "key", 0, false)
	assertCacheValue(t, second, "key", 2, true)
}

func TestCacheConcurrentSetGet(t *testing.T) {
	const workers = 8
	c := cache.New[int](workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("worker%d", id)
			for i := 0; i < 500; i++ {
				c.Set(key, i)
				value, found := c.Get(key)
				if !found || value != i {
					t.Errorf("worker %d: Get(%q) = (%d, %t), want (%d, true)", id, key, value, found, i)
					return
				}
			}
		}(worker)
	}
	wg.Wait()
}

func TestCacheConcurrentClear(t *testing.T) {
	const capacity = 8
	const keys = 24
	const workers = 6
	c := cache.New[int](capacity)
	var wg sync.WaitGroup
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 300; i++ {
				key := fmt.Sprintf("key%d", (id+i)%keys)
				c.Set(key, i)
				c.Get(key)
				if i%11 == 0 {
					c.Clear()
				}
			}
		}(worker)
	}
	wg.Wait()

	stored := 0
	for i := 0; i < keys; i++ {
		if _, found := c.Get(fmt.Sprintf("key%d", i)); found {
			stored++
		}
	}
	if stored > capacity {
		t.Fatalf("cache stores %d entries, capacity is %d", stored, capacity)
	}
	c.Clear()
	for i := 0; i < keys; i++ {
		assertCacheValue(t, c, fmt.Sprintf("key%d", i), 0, false)
	}
	c.Set("final", 42)
	assertCacheValue(t, c, "final", 42, true)
}
