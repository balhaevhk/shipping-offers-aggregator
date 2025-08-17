package httpserver

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"quoteservice/internal/domain"
	"quoteservice/internal/infra/health"
)

func postQuotes(svc domain.QuoteService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req domain.QuoteRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "validation"})
			return
		}

		resp, err := svc.GetQuotes(c.Request.Context(), req)
		switch {
		case err == nil:
			resp.Meta.CorrelationID = uuid.New().String()
			c.JSON(http.StatusOK, resp)
		case errors.Is(err, domain.ErrValidation):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "validation"})
		case errors.Is(err, domain.ErrAllProvidersFailed):
			resp.Meta.CorrelationID = uuid.New().String()
			c.JSON(http.StatusServiceUnavailable, gin.H{"meta": resp.Meta})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		}
	}
}

func getProviders(stats *health.Stats) gin.HandlerFunc {
	return func(c *gin.Context) {
		names := []string{"alpha", "beta", "gamma"}
		list := stats.Snapshot(names)
		c.JSON(http.StatusOK, list)
	}
}