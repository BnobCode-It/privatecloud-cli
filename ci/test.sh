#!/usr/bin/env ash

set -euox pipefail

go mod tidy

go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
