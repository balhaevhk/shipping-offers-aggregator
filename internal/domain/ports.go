package domain

import "context"

type Provider interface {
	// Name возвращает название провайдера (alpha, beta, gamma)
	Name() string
	// Quote запрашивает оффер у провайдера
	// string во втором результате — код ошибки (для health / статистики)
	Quote(ctx context.Context, in QuoteRequest) (Offer, string, error)
}

type QuoteService interface {
	// GetQuotes агрегирует офферы от всех провайдеров
	GetQuotes(ctx context.Context, in QuoteRequest) (QuotesResponse, error)
}