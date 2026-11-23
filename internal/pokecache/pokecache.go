package pokecache

import (
	"sync"
	"time"
)

// import using `import "pokedexcli/internal/pokecache"` I think

// blueprint = doesnt build anything -> define/build it elsewhere
type CacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	// cache map[string][]byte
	cache map[string]CacheEntry
	mu    *sync.Mutex
}

// proving it works with tests only, not touching the previous logic at all. for now
func NewCache(interval time.Duration) *Cache {
	ch := Cache{
		// cache: make(map[string][]byte),
		cache: make(map[string]CacheEntry),
		mu:    &sync.Mutex{},
	}
	// go reapLoop(interval)
	go ch.reapLoop(interval) // Cache's methods
	return &ch
}

func (c *Cache) Add(key string, val []byte) {
	// "adding existing key replaces its value"
	c.mu.Lock()
	defer c.mu.Unlock()
	// c.cache[key] = val
	c.cache[key] = CacheEntry{time.Now(), val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	// "return stored bytes and true when key exists"
	// "or nil and false when it doesnt"
	c.mu.Lock()
	defer c.mu.Unlock()
	cache, ok := c.cache[key]
	if !ok {
		return nil, false
	} else {
		// return cache, true
		return cache.val, true
	}
}

// need it for "reaping entries" too
// c.mu.Lock()
// defer c.mu.Unlock()
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mu.Lock()
		// defer c.mu.Unlock()
		for i, v := range c.cache {
			// if v.createdAt > time.Now().Add(-interval) {
			// see CH2 L4 for more
			if v.createdAt.Before(time.Now().Add(-interval)) {
				delete(c.cache, i)
			}
		}
		c.mu.Unlock()
	}
}
