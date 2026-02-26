package pokecache

import "time"

type Cache struct {
	cache map[string]cacheEntry
}

type cacheEntry struct {
	val      []byte
	createAt time.Time
}

func newCache() Cache {

	return Cache{
		cache: make(map[string]cacheEntry),
	}
}

func (c *Cache) Add(key string, val []byte) {

	c.cache[key] = cacheEntry{
		val:      val,
		createAt: time.Now().UTC(),
	}

}

func (c *Cache) Get(key string) ([]byte, bool) {

	cachE, ok := c.cache[key]
	return cachE.val, ok

}
