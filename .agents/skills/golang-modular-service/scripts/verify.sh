#!/usr/bin/env bash
set -e

gofmt -s -w .
go vet ./...
golangci-lint run
