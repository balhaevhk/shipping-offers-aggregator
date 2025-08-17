package currency

func NormalizeToEUR(price float64, currency string) float64 {
	switch currency {
	case "EUR":
		return price
	case "USD":
		return price * 0.92
	case "RUB":
		return price * 0.010
	default:
		return price
	}
}