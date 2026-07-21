package blockmanager

// lruCache je keš fiksnog kapaciteta: kad se napuni, izbacuje najređe
// korišćen (least recently used) blok.
type lruCache struct {
	capacity int
	data     map[string][]byte
	lastUsed map[string]int
	clock    int
}

func newLRUCache(capacity int) *lruCache {
	return &lruCache{
		capacity: capacity,
		data:     make(map[string][]byte),
		lastUsed: make(map[string]int),
	}
}

func (c *lruCache) get(key string) ([]byte, bool) {
	value, ok := c.data[key]
	if !ok {
		return nil, false
	}
	c.clock++
	c.lastUsed[key] = c.clock
	return value, true
}

func (c *lruCache) put(key string, value []byte) {
	if _, exists := c.data[key]; exists {
		c.data[key] = value
		c.clock++
		c.lastUsed[key] = c.clock
		return
	}

	if len(c.data) >= c.capacity {
		c.evictOldest()
	}

	c.data[key] = value
	c.clock++
	c.lastUsed[key] = c.clock
}

func (c *lruCache) evictOldest() {
	var oldestKey string
	oldestTime := -1
	for key, t := range c.lastUsed {
		if oldestTime == -1 || t < oldestTime {
			oldestKey = key
			oldestTime = t
		}
	}
	delete(c.data, oldestKey)
	delete(c.lastUsed, oldestKey)
}
