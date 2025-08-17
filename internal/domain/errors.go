package domain

const (
	ErrCodeTimeout     = "timeout"
	ErrCodeHTTP5xx     = "500"
	ErrCodeHTTP4xx     = "4xx"
	ErrCodeParse       = "parse"
	ErrCodeCircuitOpen = "circuit_open"
)