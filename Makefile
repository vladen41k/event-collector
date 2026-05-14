ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: run test fmt oapi-generate

run:
	GOCACHE=$(CURDIR)/.cache/go-build go run ./cmd

test:
	GOCACHE=$(CURDIR)/.cache/go-build go test ./...

fmt:
	go fmt ./...

oapi-generate:
	go tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -config docs/api/cfg.yaml docs/api/openapi_v3.yaml
