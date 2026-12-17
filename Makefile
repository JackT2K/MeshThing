VERSION ?= 0.1.0
GO ?= go
LDFLAGS := -s -w -X main.version=$(VERSION)
BIN := meshthing

.PHONY: build test race run-mock dist dist-arm64 dist-armv7 dist-amd64 fmt proto clean

build:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BIN) ./cmd/meshthing

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

run-mock: build
	./bin/$(BIN) --mock --input=false

dist: dist-arm64 dist-armv7 dist-amd64

dist-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BIN)-arm64 ./cmd/meshthing

dist-armv7:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BIN)-armv7 ./cmd/meshthing

dist-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BIN)-amd64 ./cmd/meshthing

fmt:
	gofmt -w cmd internal/app internal/bus internal/input internal/mesh internal/server internal/transport web/embed.go

proto:
	./scripts/gen-proto.sh

clean:
	rm -rf bin dist
