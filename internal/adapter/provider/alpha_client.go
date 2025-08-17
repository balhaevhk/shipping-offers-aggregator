package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"quoteservice/internal/domain"
	"quoteservice/internal/infra/currency"
)

type Alpha struct {
	url     string
	client  *http.Client
	timeout time.Duration
}

func NewAlpha(url string, client *http.Client, timeout time.Duration) *Alpha {
	return &Alpha{url: strings.TrimRight(url, "/"), client: client, timeout: timeout}
}

func (a *Alpha) Name() string { return "alpha" }

func (a *Alpha) Quote(ctx context.Context, in domain.QuoteRequest) (domain.Offer, string, error) {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	alphaPriority := map[string]string{"standard": "std", "express": "exp"}[in.Priority]
	reqBody := map[string]any{
		"from":     in.FromZip,
		"to":       in.ToZip,
		"kg":       in.WeightKG,
		"size":     in.Dimensions,
		"priority": alphaPriority,
	}
	b, _ := json.Marshal(reqBody)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, a.url+"/quote", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return domain.Offer{}, domain.ErrCodeTimeout, err
		}
		return domain.Offer{}, domain.ErrCodeParse, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return domain.Offer{}, domain.ErrCodeHTTP5xx, fmt.Errorf("alpha %d", resp.StatusCode)
	}
	if resp.StatusCode >= 400 {
		return domain.Offer{}, domain.ErrCodeHTTP4xx, fmt.Errorf("alpha %d", resp.StatusCode)
	}

	var out struct {
		Price float64 `json:"price"`
		Eta   int     `json:"eta_days"`
		CCY   string  `json:"ccy"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return domain.Offer{}, domain.ErrCodeParse, err
	}
	priceEUR := currency.NormalizeToEUR(out.Price, out.CCY)
	return domain.Offer{
		Provider: a.Name(),
		Service:  in.Priority,
		Price:    priceEUR,
		Currency: "EUR",
		ETADays:  out.Eta,
	}, "", nil
}