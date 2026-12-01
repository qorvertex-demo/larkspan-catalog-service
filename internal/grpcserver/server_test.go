package grpcserver

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	catalogv1 "github.com/qorvertex-demo/larkspan-catalog-service/gen/catalogv1"
	"github.com/qorvertex-demo/larkspan-catalog-service/internal/catalog"
)

type emptyStore struct{ catalog.Store }

func (emptyStore) ProductBySKU(context.Context, string) (*catalog.Product, error) {
	return nil, catalog.ErrNotFound
}

type noCache struct{}

func (noCache) Get(context.Context, string) (*catalog.Product, error) { return nil, nil }
func (noCache) Set(context.Context, *catalog.Product) error           { return nil }
func (noCache) Delete(context.Context, string) error                  { return nil }

func TestGetProductMapsErrorsToGrpcCodes(t *testing.T) {
	s := &Server{svc: &catalog.Service{Store: emptyStore{}, Cache: noCache{}}}

	_, err := s.GetProduct(context.Background(), &catalogv1.GetProductRequest{Sku: ""})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("empty sku: got %v, want InvalidArgument", status.Code(err))
	}
	_, err = s.GetProduct(context.Background(), &catalogv1.GetProductRequest{Sku: "NOPE-00"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("unknown sku: got %v, want NotFound", status.Code(err))
	}
}
