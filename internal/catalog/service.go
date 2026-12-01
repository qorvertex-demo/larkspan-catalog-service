package catalog

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// MaxPageSize caps ListProducts whatever the caller asks for.
const MaxPageSize = 100

// ErrInvalidPrice is returned for a negative price.
var ErrInvalidPrice = errors.New("price must not be negative")

// Cache holds products by SKU. A miss is (nil, nil).
type Cache interface {
	Get(ctx context.Context, sku string) (*Product, error)
	Set(ctx context.Context, p *Product) error
	Delete(ctx context.Context, sku string) error
}

// ProductUpdated is the event other services receive on product.updated.
type ProductUpdated struct {
	SKU        string    `json:"sku"`
	Name       string    `json:"name"`
	PriceCents int64     `json:"priceCents"`
	Active     bool      `json:"active"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// Publisher announces catalogue changes.
type Publisher interface {
	ProductUpdated(ctx context.Context, ev ProductUpdated) error
}

// Service is the catalogue's business logic, shared by the gRPC and HTTP APIs.
type Service struct {
	Store     Store
	Cache     Cache
	Publisher Publisher
}

// GetProduct reads through the cache. A cache failure is not a lookup failure.
func (s *Service) GetProduct(ctx context.Context, sku string) (*Product, error) {
	if p, err := s.Cache.Get(ctx, sku); err == nil && p != nil {
		return p, nil
	}
	p, err := s.Store.ProductBySKU(ctx, sku)
	if err != nil {
		return nil, err
	}
	_ = s.Cache.Set(ctx, p)
	return p, nil
}

// ListProducts returns one page of active products and the token for the next.
func (s *Service) ListProducts(ctx context.Context, category, pageToken string, pageSize int) ([]Product, string, error) {
	if pageSize <= 0 || pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	// Ask for one extra row to learn whether another page exists.
	rows, err := s.Store.ListActive(ctx, category, pageToken, pageSize+1)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		next = rows[pageSize-1].SKU
	}
	return rows, next, nil
}

// Stock is sellable stock in total and per warehouse.
type Stock struct {
	SKU        string
	Available  int32
	Warehouses []StockLevel
}

// GetStock sums what is sellable across warehouses.
func (s *Service) GetStock(ctx context.Context, sku string) (*Stock, error) {
	if _, err := s.GetProduct(ctx, sku); err != nil {
		return nil, err
	}
	levels, err := s.Store.StockFor(ctx, sku)
	if err != nil {
		return nil, err
	}
	out := &Stock{SKU: sku, Warehouses: levels}
	for _, l := range levels {
		out.Available += l.Available()
	}
	return out, nil
}

// UpdatePrice changes a price, drops the cached copy and announces it.
// The database change stands even if the announcement fails; the error says so.
func (s *Service) UpdatePrice(ctx context.Context, sku string, priceCents int64) (*Product, error) {
	if priceCents < 0 {
		return nil, ErrInvalidPrice
	}
	p, err := s.Store.UpdatePrice(ctx, sku, priceCents)
	if err != nil {
		return nil, err
	}
	_ = s.Cache.Delete(ctx, sku)
	ev := ProductUpdated{SKU: p.SKU, Name: p.Name, PriceCents: p.PriceCents, Active: p.Active, UpdatedAt: p.UpdatedAt}
	if err := s.Publisher.ProductUpdated(ctx, ev); err != nil {
		return p, fmt.Errorf("price saved but product.updated not published: %w", err)
	}
	return p, nil
}
