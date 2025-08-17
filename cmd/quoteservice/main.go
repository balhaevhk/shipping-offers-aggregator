package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"quoteservice/internal/adapter/httpserver"
	"quoteservice/internal/adapter/provider"
	"quoteservice/internal/domain"
	"quoteservice/internal/infra/cache"
	"quoteservice/internal/infra/cb"
	"quoteservice/internal/infra/config"
	"quoteservice/internal/infra/health"
	"quoteservice/internal/infra/httpclient"
	"quoteservice/internal/mocks"
	"quoteservice/internal/usecase"
)

func main() {
	// Если включены моки — запускаем фейковые провайдеры вместо реальных
	if os.Getenv("USE_MOCKS") == "1" {
		mocks.Start(":9001", ":9002", ":9003")

	// Проставляем дефолтные адреса, если их не задали через ENV
		if os.Getenv("ALPHA_URL") == "" { os.Setenv("ALPHA_URL", "http://127.0.0.1:9001") }
		if os.Getenv("BETA_URL")  == "" { os.Setenv("BETA_URL",  "http://127.0.0.1:9002") }
		if os.Getenv("GAMMA_URL") == "" { os.Setenv("GAMMA_URL", "http://127.0.0.1:9003") }
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	client := httpclient.New()
	breaker := cb.New(cfg.CBThreshold, time.Duration(cfg.CBBanSec)*time.Second)
	stats := health.New(breaker)
	cch := cache.NewTTL(time.Duration(cfg.CacheTTLSec) * time.Second)

	// Таймаут для запросов к провайдерам
	timeout := time.Duration(cfg.ProviderTimeoutMS) * time.Millisecond
	// Подключаем провайдеров (Alpha, Beta, Gamma)
	providers := []domain.Provider{
		provider.NewAlpha(cfg.AlphaURL, client, timeout),
		provider.NewBeta(cfg.BetaURL, client, timeout),
		provider.NewGamma(cfg.GammaURL, client, timeout),
	}

	svc := usecase.New(providers, cch, breaker, stats, timeout)

	r := gin.Default()
	httpserver.RegisterRoutes(r, svc, stats)

	log.Println("listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}