package catalog

import (
	"context"
	"errors"
	"testing"
)

type fakeStore struct {
	products map[string]Product
	stock    map[string][]StockLevel
	reads    int
}

func (f *fakeStore) ProductBySKU(_ context.Context, sku string) (*Product, error) {
	f.reads++
	p, ok := f.products[sku]
	if !ok {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (f *fakeStore) ListActive(_ context.Context, category, after string, limit int) ([]Product, error) {
	var out []Product
	for _, sku := range []string{"BAG-20F-DOWN", "PAD-R4-INSUL", "STV-CAN-MINI", "TNT-2P-ULTRA"} {
		p, ok := f.products[sku]
		if !ok || !p.Active || (category != "" && p.Category != category) || sku <= after {
			continue
		}
		out = append(out, p)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (f *fakeStore) StockFor(_ context.Context, sku string) ([]StockLevel, error) {
	return f.stock[sku], nil
}

func (f *fakeStore) UpdatePrice(_ context.Context, sku string, price int64) (*Product, error) {
	p, ok := f.products[sku]
	if !ok {
		return nil, ErrNotFound
	}
	p.PriceCents = price
	f.products[sku] = p
	return &p, nil
}

type fakeCache struct{ m map[string]*Product }

func (c *fakeCache) Get(_ context.Context, sku string) (*Product, error) { return c.m[sku], nil }
func (c *fakeCache) Set(_ context.Context, p *Product) error             { c.m[p.SKU] = p; return nil }
func (c *fakeCache) Delete(_ context.Context, sku string) error          { delete(c.m, sku); return nil }

type fakePublisher struct {
	sent []ProductUpdated
	err  error
}

func (p *fakePublisher) ProductUpdated(_ context.Context, ev ProductUpdated) error {
	if p.err != nil {
		return p.err
	}
	p.sent = append(p.sent, ev)
	return nil
}

func newService() (*Service, *fakeStore, *fakeCache, *fakePublisher) {
	st := &fakeStore{
		products: map[string]Product{
			"TNT-2P-ULTRA": {SKU: "TNT-2P-ULTRA", Name: "Ridgeback 2P Ultralight Tent", Category: "shelter", PriceCents: 38900, Active: true},
			"BAG-20F-DOWN": {SKU: "BAG-20F-DOWN", Name: "20F Down Bag", Category: "sleep", PriceCents: 27450, Active: true},
			"PAD-R4-INSUL": {SKU: "PAD-R4-INSUL", Name: "Air Pad R4.2", Category: "sleep", PriceCents: 15900, Active: true},
			"STV-CAN-MINI": {SKU: "STV-CAN-MINI", Name: "Canister Mini Stove", Category: "cook", PriceCents: 5495, Active: false},
		},
		stock: map[string][]StockLevel{
			"TNT-2P-ULTRA": {{SKU: "TNT-2P-ULTRA", WarehouseCode: "ATL2", OnHand: 3, Reserved: 1}, {SKU: "TNT-2P-ULTRA", WarehouseCode: "RNO1", OnHand: 12, Reserved: 14}},
		},
	}
	c := &fakeCache{m: map[string]*Product{}}
	pub := &fakePublisher{}
	return &Service{Store: st, Cache: c, Publisher: pub}, st, c, pub
}

func TestGetProductReadsThroughTheCache(t *testing.T) {
	svc, st, _, _ := newService()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := svc.GetProduct(ctx, "TNT-2P-ULTRA"); err != nil {
			t.Fatal(err)
		}
	}
	if st.reads != 1 {
		t.Fatalf("store read %d times, want 1 (later reads come from the cache)", st.reads)
	}
}

func TestGetProductUnknownSKU(t *testing.T) {
	svc, _, _, _ := newService()
	if _, err := svc.GetProduct(context.Background(), "NOPE-00"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestListProductsPagesWithAToken(t *testing.T) {
	svc, _, _, _ := newService()
	ctx := context.Background()
	page, next, err := svc.ListProducts(ctx, "", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].SKU != "BAG-20F-DOWN" || next != "PAD-R4-INSUL" {
		t.Fatalf("first page = %v, next = %q", page, next)
	}
	page, next, _ = svc.ListProducts(ctx, "", next, 2)
	if len(page) != 1 || page[0].SKU != "TNT-2P-ULTRA" || next != "" {
		t.Fatalf("second page = %v, next = %q (the inactive stove is never listed)", page, next)
	}
}

func TestGetStockNeverCountsReservedStockAsSellable(t *testing.T) {
	svc, _, _, _ := newService()
	st, err := svc.GetStock(context.Background(), "TNT-2P-ULTRA")
	if err != nil {
		t.Fatal(err)
	}
	// ATL2 has 2 sellable; RNO1 is over-reserved and contributes 0, not -2.
	if st.Available != 2 {
		t.Fatalf("available = %d, want 2", st.Available)
	}
}

func TestUpdatePricePublishesAndDropsTheCachedCopy(t *testing.T) {
	svc, _, c, pub := newService()
	ctx := context.Background()
	if _, err := svc.GetProduct(ctx, "TNT-2P-ULTRA"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdatePrice(ctx, "TNT-2P-ULTRA", 35900); err != nil {
		t.Fatal(err)
	}
	if _, cached := c.m["TNT-2P-ULTRA"]; cached {
		t.Fatal("the stale price is still cached")
	}
	if len(pub.sent) != 1 || pub.sent[0].PriceCents != 35900 {
		t.Fatalf("published %v, want one event at 35900", pub.sent)
	}
}

func TestUpdatePriceRefusesANegativePrice(t *testing.T) {
	svc, _, _, pub := newService()
	if _, err := svc.UpdatePrice(context.Background(), "TNT-2P-ULTRA", -1); !errors.Is(err, ErrInvalidPrice) {
		t.Fatalf("got %v, want ErrInvalidPrice", err)
	}
	if len(pub.sent) != 0 {
		t.Fatal("a refused change was published")
	}
}

func TestUpdatePriceReportsAnUnpublishedChange(t *testing.T) {
	svc, _, _, pub := newService()
	pub.err = errors.New("broker down")
	p, err := svc.UpdatePrice(context.Background(), "TNT-2P-ULTRA", 35900)
	if err == nil || p == nil || p.PriceCents != 35900 {
		t.Fatalf("got (%v, %v), want the saved product and an error", p, err)
	}
}
