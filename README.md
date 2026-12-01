> **Part of the [QorVertex live demo](https://qorvertex.com).** A small sample application that shows one part of Larkspan Outfitters, a fictional retailer whose repositories span two generations of technology, coupled through shared databases, message queues and API contracts. It is intentionally minimal and not production code.

# catalog-service

> **Larkspan Outfitters is a fictional company.** This repository is sample code
> written for the QorVertex demo; the business, its people and its data are invented.

The product catalogue, in Go. It serves `larkspan.catalog.v1.CatalogService`
(from the `contracts` repository) over gRPC to the storefront BFF and to
order-service, and announces every price change on Kafka.

| | |
|---|---|
| gRPC (`:9090`) | `GetProduct`, `ListProducts`, `GetStock` |
| HTTP (`:8080`) | `GET /healthz`, `PUT /admin/products/{sku}/price` |
| reads | `commerce.products`, `commerce.stock_levels` (GORM; schema owned by `commerce-db`) |
| writes | `commerce.products.price_cents` |
| publishes | Kafka `product.updated`, keyed by SKU |
| cache | Redis, 5 minutes per product |

## Configuration

| variable | default |
|---|---|
| `DATABASE_URL` | (required) a PostgreSQL DSN |
| `REDIS_ADDR` | `redis:6379` |
| `KAFKA_BROKERS` | `kafka:9092` (comma-separated) |
| `GRPC_ADDR` / `HTTP_ADDR` | `:9090` / `:8080` |

## Build and test

```bash
go test ./...
docker build -t larkspan/catalog-service .   # runs vet and the tests too
```

`gen/catalogv1` is generated from `contracts/proto/larkspan/catalog/v1/catalog.proto`.
With the contracts repository checked out beside this one, and `protoc`,
`protoc-gen-go` and `protoc-gen-go-grpc` installed:

```bash
./scripts/generate.sh
```

## License

MIT
