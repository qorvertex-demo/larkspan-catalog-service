// Package grpcserver serves larkspan.catalog.v1.CatalogService (contracts repo).
package grpcserver

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	catalogv1 "github.com/qorvertex-demo/larkspan-catalog-service/gen/catalogv1"
	"github.com/qorvertex-demo/larkspan-catalog-service/internal/catalog"
)

// Currency is fixed until the storefront sells outside the US.
const Currency = "USD"

// Server implements catalogv1.CatalogServiceServer.
type Server struct {
	catalogv1.UnimplementedCatalogServiceServer
	svc *catalog.Service
}

// Register adds the catalogue service to a gRPC server.
func Register(s *grpc.Server, svc *catalog.Service) {
	catalogv1.RegisterCatalogServiceServer(s, &Server{svc: svc})
}

func (s *Server) GetProduct(ctx context.Context, req *catalogv1.GetProductRequest) (*catalogv1.Product, error) {
	if req.GetSku() == "" {
		return nil, status.Error(codes.InvalidArgument, "sku is required")
	}
	p, err := s.svc.GetProduct(ctx, req.GetSku())
	if err != nil {
		return nil, toStatus(err)
	}
	return toProto(p), nil
}

func (s *Server) ListProducts(ctx context.Context, req *catalogv1.ListProductsRequest) (*catalogv1.ListProductsResponse, error) {
	rows, next, err := s.svc.ListProducts(ctx, req.GetCategory(), req.GetPageToken(), int(req.GetPageSize()))
	if err != nil {
		return nil, toStatus(err)
	}
	out := &catalogv1.ListProductsResponse{NextPageToken: next}
	for i := range rows {
		out.Products = append(out.Products, toProto(&rows[i]))
	}
	return out, nil
}

func (s *Server) GetStock(ctx context.Context, req *catalogv1.GetStockRequest) (*catalogv1.StockLevel, error) {
	st, err := s.svc.GetStock(ctx, req.GetSku())
	if err != nil {
		return nil, toStatus(err)
	}
	out := &catalogv1.StockLevel{Sku: st.SKU, Available: st.Available}
	for _, w := range st.Warehouses {
		out.Warehouses = append(out.Warehouses, &catalogv1.WarehouseStock{
			WarehouseCode: w.WarehouseCode, Available: w.Available(),
		})
	}
	return out, nil
}

func toProto(p *catalog.Product) *catalogv1.Product {
	return &catalogv1.Product{
		Sku: p.SKU, Name: p.Name, Category: p.Category,
		PriceCents: p.PriceCents, Currency: Currency, Active: p.Active,
	}
}

func toStatus(err error) error {
	if errors.Is(err, catalog.ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.Internal, "catalogue lookup failed")
}
