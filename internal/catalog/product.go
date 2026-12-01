// Package catalog serves the product catalogue from the commerce schema.
//
// The schema belongs to commerce-db; this service reads products and stock and
// is the one writer of a product's price.
package catalog

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// ErrNotFound is returned when a SKU was never sold.
var ErrNotFound = errors.New("product not found")

// Product is a row of commerce.products.
type Product struct {
	SKU        string    `gorm:"column:sku;primaryKey"`
	Name       string    `gorm:"column:name"`
	Category   string    `gorm:"column:category"`
	PriceCents int64     `gorm:"column:price_cents"`
	Active     bool      `gorm:"column:active"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

// TableName maps Product to the commerce schema owned by commerce-db.
func (Product) TableName() string { return "commerce.products" }

// StockLevel is a row of commerce.stock_levels. Reserved stock is not sellable.
type StockLevel struct {
	SKU           string `gorm:"column:sku;primaryKey"`
	WarehouseCode string `gorm:"column:warehouse_code;primaryKey"`
	OnHand        int32  `gorm:"column:on_hand"`
	Reserved      int32  `gorm:"column:reserved"`
}

// TableName maps StockLevel to the commerce schema owned by commerce-db.
func (StockLevel) TableName() string { return "commerce.stock_levels" }

// Available is what can still be sold from this warehouse.
func (s StockLevel) Available() int32 {
	if s.Reserved >= s.OnHand {
		return 0
	}
	return s.OnHand - s.Reserved
}

// Store is the persistence the service needs; GormStore is the real one.
type Store interface {
	ProductBySKU(ctx context.Context, sku string) (*Product, error)
	ListActive(ctx context.Context, category, afterSKU string, limit int) ([]Product, error)
	StockFor(ctx context.Context, sku string) ([]StockLevel, error)
	UpdatePrice(ctx context.Context, sku string, priceCents int64) (*Product, error)
}

// GormStore reads and writes the commerce schema through GORM.
type GormStore struct {
	DB *gorm.DB
}

func (s *GormStore) ProductBySKU(ctx context.Context, sku string) (*Product, error) {
	var p Product
	err := s.DB.WithContext(ctx).Where("sku = ?", sku).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *GormStore) ListActive(ctx context.Context, category, afterSKU string, limit int) ([]Product, error) {
	q := s.DB.WithContext(ctx).Where("active = ?", true)
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if afterSKU != "" {
		q = q.Where("sku > ?", afterSKU)
	}
	var out []Product
	err := q.Order("sku").Limit(limit).Find(&out).Error
	return out, err
}

func (s *GormStore) StockFor(ctx context.Context, sku string) ([]StockLevel, error) {
	var out []StockLevel
	err := s.DB.WithContext(ctx).Where("sku = ?", sku).Order("warehouse_code").Find(&out).Error
	return out, err
}

func (s *GormStore) UpdatePrice(ctx context.Context, sku string, priceCents int64) (*Product, error) {
	var p Product
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&Product{}).Where("sku = ?", sku).
			Updates(map[string]any{"price_cents": priceCents, "updated_at": time.Now().UTC()})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		return tx.Where("sku = ?", sku).First(&p).Error
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}
