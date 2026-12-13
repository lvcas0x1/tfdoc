.PHONY: ci build test lint fmt licenses

BIN := bin/tfdoc

# ci runs every project check locally; the project uses no hosted CI.
# Run it before pushing or merging.
ci: lint test build licenses
	./$(BIN) version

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
# Packages whose license go-licenses cannot classify, verified by hand:
# github.com/segmentio/asm is MIT-0 (OSI-approved), via the MCP Go SDK.
GO_LICENSES_IGNORE := --ignore github.com/segmentio/asm

licenses:
	go run $(GO_LICENSES) check ./... --allowed_licenses=$(ALLOWED_LICENSES) $(GO_LICENSES_IGNORE)
