#!/usr/bin/env bash
# Regenerate gen/catalogv1 from the contracts repository's catalog.proto.
# Expects the contracts repository checked out beside this one (CONTRACTS_DIR).
set -euo pipefail
cd "$(dirname "$0")/.."
CONTRACTS_DIR="${CONTRACTS_DIR:-../larkspan-contracts}"
PROTO=larkspan/catalog/v1/catalog.proto
PKG=github.com/qorvertex-demo/larkspan-catalog-service/gen/catalogv1

protoc -I "$CONTRACTS_DIR/proto" \
  --go_out=gen/catalogv1 --go_opt=paths=source_relative --go_opt="M$PROTO=$PKG" \
  --go-grpc_out=gen/catalogv1 --go-grpc_opt=paths=source_relative --go-grpc_opt="M$PROTO=$PKG" \
  "$PROTO"
# paths=source_relative mirrors the proto path; flatten into gen/catalogv1.
mv gen/catalogv1/larkspan/catalog/v1/*.go gen/catalogv1/
rm -rf gen/catalogv1/larkspan
