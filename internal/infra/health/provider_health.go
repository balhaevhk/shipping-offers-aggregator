package health

import (
	"sync"

	"quoteservice/internal/infra/cb"
)

type ProviderHealth struct {
	Name        string  `json:"name"`
	OKRatio     float64 `json:"ok_ratio"`
	FailCount   int     `json:"fail_count"`
	CircuitOpen bool    `json:"circuit_open"`
}

type Stats struct {
	mu   sync.Mutex
	ok   map[string]int
	fail map[string]int
	cb   *cb.CircuitBreaker
}

func New(cbreaker *cb.CircuitBreaker) *Stats {
	return &Stats{
		ok:   make(map[string]int),
		fail: make(map[string]int),
		cb:   cbreaker,
	}
}

func (s *Stats) Record(name string, success bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if success {
		s.ok[name]++
	} else {
		s.fail[name]++
	}
}

func (s *Stats) Snapshot(names []string) []ProviderHealth {
	out := make([]ProviderHealth, 0, len(names))
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range names {
		okc, fc := s.ok[n], s.fail[n]
		total := okc + fc
		ratio := 0.0
		if total > 0 {
			ratio = float64(okc) / float64(total)
		}
		out = append(out, ProviderHealth{
			Name:        n,
			OKRatio:     ratio,
			FailCount:   fc,
			CircuitOpen: s.cb.IsOpen(n),
		})
	}
	return out
}