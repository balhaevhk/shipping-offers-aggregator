package cb

import (
	"sync"
	"time"
)

type state struct {
	failedStreak int
	banUntil     time.Time
}

type CircuitBreaker struct {
	mu        sync.Mutex
	state     map[string]*state
	threshold int
	ban       time.Duration
}

func New(threshold int, ban time.Duration) *CircuitBreaker {
	return &CircuitBreaker{state: make(map[string]*state), threshold: threshold, ban: ban}
}

func (c *CircuitBreaker) Allow(name string) bool {
	c.mu.Lock()
	s, ok := c.state[name]
	if !ok {
		s = &state{}
		c.state[name] = s
	}
	open := time.Now().Before(s.banUntil)
	c.mu.Unlock()
	return !open
}

func (c *CircuitBreaker) Report(name string, success bool) {
	c.mu.Lock()
	s, ok := c.state[name]
	if !ok {
		s = &state{}
		c.state[name] = s
	}
	if success {
		s.failedStreak = 0
		s.banUntil = time.Time{}
	} else {
		s.failedStreak++
		if s.failedStreak >= c.threshold {
			s.banUntil = time.Now().Add(c.ban)
		}
	}
	c.mu.Unlock()
}

func (c *CircuitBreaker) IsOpen(name string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.state[name]
	if !ok {
		return false
	}
	return time.Now().Before(s.banUntil)
}