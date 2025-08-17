package usecase

import (
	"context"
	"sort"
	"sync"
	"time"

	"quoteservice/internal/domain"
	"quoteservice/internal/infra/cache"
	"quoteservice/internal/infra/cb"
	"quoteservice/internal/infra/health"
)

type Service struct {
	providers       []domain.Provider
	cache           *cache.TTLCache
	cb              *cb.CircuitBreaker
	health          *health.Stats
	providerTimeout time.Duration
}

func New(providers []domain.Provider, cch *cache.TTLCache, breaker *cb.CircuitBreaker, stats *health.Stats, pt time.Duration) *Service {
	return &Service{providers: providers, cache: cch, cb: breaker, health: stats, providerTimeout: pt}
}

func (s *Service) GetQuotes(ctx context.Context, in domain.QuoteRequest) (domain.QuotesResponse, error) {
	if err := in.Validate(); err != nil {
		return domain.QuotesResponse{}, domain.ErrValidation
	}

	key, _ := in.StableKey()
	if v, ok := s.cache.Get(key); ok {
		v.Meta.CacheHit = true
		return v, nil
	}

	meta := domain.Meta{
		ProvidersContacted: []string{"alpha", "beta", "gamma"},
		Errors:             map[string]string{},
		CacheHit:           false,
	}
	var mu sync.Mutex
	offers := make([]domain.Offer, 0, len(s.providers))

	var wg sync.WaitGroup
	wg.Add(len(s.providers))
	for _, p := range s.providers {
		p := p
		go func() {
			defer wg.Done()
			name := p.Name()
			if !s.cb.Allow(name) {
				mu.Lock()
				meta.Errors[name] = domain.ErrCodeCircuitOpen
				mu.Unlock()
				return
			}
			off, code, err := p.Quote(ctx, in)
			ok := err == nil
			s.cb.Report(name, ok)
			s.health.Record(name, ok)

			mu.Lock()
			if ok {
				offers = append(offers, off)
			} else if code != "" {
				meta.Errors[name] = code
			}
			mu.Unlock()
		}()
	}
	wg.Wait()

	if len(offers) == 0 {
		return domain.QuotesResponse{Meta: meta}, domain.ErrAllProvidersFailed
	}

	sort.Slice(offers, func(i, j int) bool { return offers[i].Price < offers[j].Price })
	resp := domain.QuotesResponse{Offers: offers, Meta: meta}
	s.cache.Set(key, resp)
	return resp, nil
}