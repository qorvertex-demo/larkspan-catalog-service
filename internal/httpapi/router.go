// Package httpapi is the catalogue's small HTTP surface: health, and the price
// endpoint the merchandising team's tools call.
package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/qorvertex-demo/larkspan-catalog-service/internal/catalog"
)

type priceRequest struct {
	PriceCents *int64 `json:"priceCents" binding:"required"`
}

// NewRouter builds the Gin engine.
func NewRouter(svc *catalog.Service) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	admin := r.Group("/admin")
	admin.PUT("/products/:sku/price", func(c *gin.Context) {
		var req priceRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "priceCents is required"})
			return
		}
		p, err := svc.UpdatePrice(c.Request.Context(), c.Param("sku"), *req.PriceCents)
		switch {
		case errors.Is(err, catalog.ErrInvalidPrice):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, catalog.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case err != nil && p == nil:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "price not saved"})
		case err != nil:
			// Saved, but the event did not go out: tell the caller to retry it.
			c.JSON(http.StatusAccepted, gin.H{"sku": p.SKU, "priceCents": p.PriceCents, "warning": err.Error()})
		default:
			c.JSON(http.StatusOK, gin.H{"sku": p.SKU, "priceCents": p.PriceCents})
		}
	})
	return r
}
