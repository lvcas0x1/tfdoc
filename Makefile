.PHONY: build test lint fmt licenses

BIN := bin/tfdoc

build:
	go build -o $(BIN) ./cmd/tfdoc

test:
	go test ./...

# lint uses only the Go toolchain: formatting check and go vet.
lint:
	@unformatted="$$(gofmt -l cmd internal agent)"; \
	if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi
	go vet ./...

fmt:
	gofmt -w cmd internal agent

# Allowed licenses for dependencies (design D17). MPL-2.0 modules are used unmodified.
ALLOWED_LICENSES := MIT,Apache-2.0,BSD-2-Clause,BSD-3-Clause,ISC,MPL-2.0,Unicode-DFS-2016
GO_LICENSES := github.com/google/go-licenses/v2@v2.0.1

licenses:
	go run $(GO_LICENSES) check ./... --allowed_licenses=$(ALLOWED_LICENSES)
