package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"quoteservice/internal/domain"
	"quoteservice/internal/infra/currency"
)

type Beta struct {
	url     string
	client  *http.Client
	timeout time.Duration
}

func NewBeta(url string, client *http.Client, timeout time.Duration) *Beta {
	return &Beta{url: strings.TrimRight(url, "/"), client: client, timeout: timeout}
}

func (b *Beta) Name() string { return "beta" }

func (b *Beta) Quote(ctx context.Context, in domain.QuoteRequest) (domain.Offer, string, error) {
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()

	q := fmt.Sprintf("%s/q?from=%s&to=%s&kg=%.3f&l=%d&w=%d&h=%d&prio=%s",
		b.url, in.FromZip, in.ToZip, in.WeightKG, in.Dimensions[0], in.Dimensions[1], in.Dimensions[2], in.Priority)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, q, nil)
	resp, err := b.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return domain.Offer{}, domain.ErrCodeTimeout, err
		}
		return domain.Offer{}, domain.ErrCodeParse, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return domain.Offer{}, domain.ErrCodeHTTP5xx, fmt.Errorf("beta %d", resp.StatusCode)
	}
	if resp.StatusCode >= 400 {
		return domain.Offer{}, domain.ErrCodeHTTP4xx, fmt.Errorf("beta %d", resp.StatusCode)
	}

	var out struct {
		Amount string `json:"amount"`
		Days   int    `json:"delivery_days"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return domain.Offer{}, domain.ErrCodeParse, err
	}
	amt, err := strconv.ParseFloat(out.Amount, 64)
	if err != nil {
		return domain.Offer{}, domain.ErrCodeParse, err
	}
	priceEUR := currency.NormalizeToEUR(amt, "EUR")
	return domain.Offer{
		Provider: b.Name(),
		Service:  in.Priority,
		Price:    priceEUR,
		Currency: "EUR",
		ETADays:  out.Days,
	}, "", nil
}