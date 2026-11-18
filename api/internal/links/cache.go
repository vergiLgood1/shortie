package links

import (
	"container/list"
	"sync"
	"time"
)

type cacheEntry struct {
	slug      string
	link      Link
	expiresAt time.Time
}

// Cache keeps hot slugs in memory so the redirect path avoids the database.
// It is not safe for multiple processes; the service runs one instance.
type Cache struct {
	mu       sync.Mutex
	capacity int
	ttl      time.Duration
	order    *list.List
	items    map[string]*list.Element
	now      func() time.Time
}

func NewCache(capacity int, ttl time.Duration) *Cache {
	if capacity <= 0 {
		capacity = 1024
	}
	return &Cache{
		capacity: capacity,
		ttl:      ttl,
		order:    list.New(),
		items:    make(map[string]*list.Element, capacity),
		now:      time.Now,
	}
}

func (c *Cache) Get(slug string) (Link, bool) {
	return c.GetAt(slug, c.now())
}

// GetAt exists so tests can jump past the TTL without sleeping.
func (c *Cache) GetAt(slug string, now time.Time) (Link, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.items[slug]
	if !ok {
		return Link{}, false
	}
	entry := el.Value.(*cacheEntry)
	if now.After(entry.expiresAt) {
		c.removeElement(el)
		return Link{}, false
	}
	c.order.MoveToFront(el)
	return entry.link, true
}

func (c *Cache) Set(slug string, l Link) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[slug]; ok {
		entry := el.Value.(*cacheEntry)
		entry.link = l
		entry.expiresAt = c.now().Add(c.ttl)
		c.order.MoveToFront(el)
		return
	}

	el := c.order.PushFront(&cacheEntry{slug: slug, link: l, expiresAt: c.now().Add(c.ttl)})
	c.items[slug] = el
	if c.order.Len() > c.capacity {
		if oldest := c.order.Back(); oldest != nil {
			c.removeElement(oldest)
		}
	}
}

func (c *Cache) Delete(slug string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[slug]; ok {
		c.removeElement(el)
	}
}

func (c *Cache) removeElement(el *list.Element) {
	entry := el.Value.(*cacheEntry)
	c.order.Remove(el)
	delete(c.items, entry.slug)
}
