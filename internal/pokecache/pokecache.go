package pokecache

import(
	"time"
	"sync"
)


type Cache struct {
	cache map[string]cacheEntry
	mu sync.Mutex

}
type cacheEntry struct {
	createdAt time.Time
	val []byte
}

func NewCache(interval time.Duration) *Cache{
	newCache := &Cache{
		cache: make(map[string]cacheEntry),
	}
	go newCache.reapLoop(interval)
	return newCache
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	newVal := cacheEntry{
		createdAt: time.Now(),
		val: value,
	}
	c.cache[key] = newVal
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.cache[key]
	return val.val, ok
}

func (c *Cache) reapLoop (interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mu.Lock()
		for i := range c.cache {
			if time.Since(c.cache[i].createdAt) > interval {
				delete(c.cache, i)
			}
		}
		c.mu.Unlock()
	}
}