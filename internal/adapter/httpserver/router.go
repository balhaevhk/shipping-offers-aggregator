package httpserver

import (
	"github.com/gin-gonic/gin"

	"quoteservice/internal/domain"
	"quoteservice/internal/infra/health"
)

func RegisterRoutes(r *gin.Engine, svc domain.QuoteService, stats *health.Stats) {
	r.POST("/quotes", postQuotes(svc))
	r.GET("/providers", getProviders(stats))
}