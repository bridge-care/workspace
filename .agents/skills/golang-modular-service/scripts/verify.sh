#!/usr/bin/env bash
set -e

gofmt -s -w .
go vet ./...
GOMAXPROCS=4 golangci-lint run --concurrency=2
