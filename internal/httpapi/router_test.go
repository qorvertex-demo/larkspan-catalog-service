package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/qorvertex-demo/larkspan-catalog-service/internal/catalog"
)

type oneProduct struct{ catalog.Store }

func (oneProduct) UpdatePrice(_ context.Context, sku string, price int64) (*catalog.Product, error) {
	if sku != "TNT-2P-ULTRA" {
		return nil, catalog.ErrNotFound
	}
	return &catalog.Product{SKU: sku, PriceCents: price}, nil
}

type nopCache struct{}

func (nopCache) Get(context.Context, string) (*catalog.Product, error) { return nil, nil }
func (nopCache) Set(context.Context, *catalog.Product) error           { return nil }
func (nopCache) Delete(context.Context, string) error                  { return nil }

type nopPublisher struct{}

func (nopPublisher) ProductUpdated(context.Context, catalog.ProductUpdated) error { return nil }

func TestPriceEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(&catalog.Service{Store: oneProduct{}, Cache: nopCache{}, Publisher: nopPublisher{}})

	cases := []struct {
		name, sku, body string
		want            int
	}{
		{"saved", "TNT-2P-ULTRA", `{"priceCents": 35900}`, http.StatusOK},
		{"missing price", "TNT-2P-ULTRA", `{}`, http.StatusBadRequest},
		{"negative", "TNT-2P-ULTRA", `{"priceCents": -5}`, http.StatusBadRequest},
		{"unknown sku", "NOPE-00", `{"priceCents": 100}`, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPut, "/admin/products/"+tc.sku+"/price", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("status %d, want %d (%s)", w.Code, tc.want, w.Body.String())
			}
		})
	}
}
