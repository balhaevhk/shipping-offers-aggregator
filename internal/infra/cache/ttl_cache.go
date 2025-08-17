package cache

import (
	"sync"
	"time"

	"quoteservice/internal/domain"
)

type entry struct {
	expiresAt time.Time
	value     domain.QuotesResponse
}

type TTLCache struct {
	mu   sync.RWMutex
	data map[string]entry
	ttl  time.Duration
}

func NewTTL(ttl time.Duration) *TTLCache {
	return &TTLCache{data: make(map[string]entry), ttl: ttl}
}

func (c *TTLCache) Get(key string) (domain.QuotesResponse, bool) {
	c.mu.RLock()
	e, ok := c.data[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expiresAt) {
		return domain.QuotesResponse{}, false
	}
	return e.value, true
}

func (c *TTLCache) Set(key string, v domain.QuotesResponse) {
	c.mu.Lock()
	c.data[key] = entry{expiresAt: time.Now().Add(c.ttl), value: v}
	c.mu.Unlock()
}