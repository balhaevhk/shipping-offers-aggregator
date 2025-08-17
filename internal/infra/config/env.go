package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AlphaURL          string
	BetaURL           string
	GammaURL          string
	ProviderTimeoutMS int
	CacheTTLSec       int
	CBThreshold       int
	CBBanSec          int
}

func Load() (*Config, error) {
	cfg := &Config{
		AlphaURL:          os.Getenv("ALPHA_URL"),
		BetaURL:           os.Getenv("BETA_URL"),
		GammaURL:          os.Getenv("GAMMA_URL"),
		ProviderTimeoutMS: getEnvInt("PROVIDER_TIMEOUT_MS", 500),
		CacheTTLSec:       getEnvInt("CACHE_TTL_SEC", 60),
		CBThreshold:       getEnvInt("CB_THRESHOLD", 3),
		CBBanSec:          getEnvInt("CB_BAN_SEC", 30),
	}
	if cfg.AlphaURL == "" || cfg.BetaURL == "" || cfg.GammaURL == "" {
		return nil, fmt.Errorf("ALPHA_URL, BETA_URL, GAMMA_URL are required")
	}
	return cfg, nil
}

func getEnvInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}