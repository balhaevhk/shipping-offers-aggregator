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

type Gamma struct {
	url     string
	client  *http.Client
	timeout time.Duration
}

func NewGamma(url string, client *http.Client, timeout time.Duration) *Gamma {
	return &Gamma{url: strings.TrimRight(url, "/"), client: client, timeout: timeout}
}

func (g *Gamma) Name() string { return "gamma" }

func (g *Gamma) Quote(ctx context.Context, in domain.QuoteRequest) (domain.Offer, string, error) {
	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	body := map[string]any{
		"source":   in.FromZip,
		"dest":     in.ToZip,
		"weight_g": int(in.WeightKG*1000.0 + 0.5),
		"dim": map[string]int{
			"l": in.Dimensions[0], "w": in.Dimensions[1], "h": in.Dimensions[2],
		},
		"speed": in.Priority,
	}
	b, _ := json.Marshal(body)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, g.url+"/calc", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return domain.Offer{}, domain.ErrCodeTimeout, err
		}
		return domain.Offer{}, domain.ErrCodeParse, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return domain.Offer{}, domain.ErrCodeHTTP5xx, fmt.Errorf("gamma %d", resp.StatusCode)
	}
	if resp.StatusCode >= 400 {
		return domain.Offer{}, domain.ErrCodeHTTP4xx, fmt.Errorf("gamma %d", resp.StatusCode)
	}

	var out struct {
		PriceCents int `json:"price_cents"`
		ETA        struct {
			Min int `json:"min"`
			Max int `json:"max"`
		} `json:"eta"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return domain.Offer{}, domain.ErrCodeParse, err
	}
	priceEUR := currency.NormalizeToEUR(float64(out.PriceCents)/100.0, "EUR")
	return domain.Offer{
		Provider: g.Name(),
		Service:  in.Priority,
		Price:    priceEUR,
		Currency: "EUR",
		ETADays:  out.ETA.Max,
	}, "", nil
}