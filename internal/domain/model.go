package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

type QuoteRequest struct {
	FromZip    string  `json:"from_zip"`
	ToZip      string  `json:"to_zip"`
	WeightKG   float64 `json:"weight_kg"`
	Dimensions [3]int  `json:"dimensions_cm"`
	Priority   string  `json:"priority"`
}

func (q *QuoteRequest) Validate() error {
	if len(q.FromZip) < 3 || len(q.FromZip) > 10 {
		return fmt.Errorf("from_zip length")
	}
	if len(q.ToZip) < 3 || len(q.ToZip) > 10 {
		return fmt.Errorf("to_zip length")
	}
	if q.WeightKG <= 0 || math.IsNaN(q.WeightKG) || math.IsInf(q.WeightKG, 0) {
		return fmt.Errorf("weight_kg")
	}
	for _, d := range q.Dimensions {
		if d <= 0 {
			return fmt.Errorf("dimensions_cm")
		}
	}
	if q.Priority != "standard" && q.Priority != "express" {
		return fmt.Errorf("priority")
	}
	return nil
}

// StableKey возвращает стабильный хэш-запроса (для кеша)
func (q *QuoteRequest) StableKey() (string, error) {
	b, err := json.Marshal(q)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

type Offer struct {
	Provider string  `json:"provider"`
	Service  string  `json:"service"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
	ETADays  int     `json:"eta_days"`
}

type Meta struct {
	ProvidersContacted []string          `json:"providers_contacted"`
	Errors             map[string]string `json:"errors"`
	CacheHit           bool              `json:"cache_hit"`
	CorrelationID      string            `json:"correlation_id"`
}

type QuotesResponse struct {
	Offers []Offer `json:"offers"`
	Meta   Meta    `json:"meta"`
}

var (
	ErrValidation         = errors.New("validation")
	ErrAllProvidersFailed = errors.New("all providers failed")
)