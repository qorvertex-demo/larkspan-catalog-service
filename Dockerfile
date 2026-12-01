FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go vet ./... && go test ./... && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/catalog-service ./cmd/catalog-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/catalog-service /catalog-service
EXPOSE 8080 9090
ENTRYPOINT ["/catalog-service"]
