.PHONY: build dev test fmt lint clean frontend-install frontend-dev frontend-build full

# Go binary
BINARY=atproto-did-explorer

# Frontend dist directory (go:embed source)
EMBED_DIR=internal/embed/dist

build:
	go build -o $(BINARY) ./cmd/server

dev:
	go run ./cmd/server

test:
	go test ./... -count=1 -v

fmt:
	gofmt -w .

lint: fmt
	go vet ./...

clean:
	rm -f $(BINARY)
	rm -rf $(EMBED_DIR)

# Frontend
frontend-install:
	cd frontend && npm install

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build
	rm -rf $(EMBED_DIR)
	cp -r frontend/dist $(EMBED_DIR)

# Full build (frontend + embed + Go binary)
full: frontend-build build

# Quick dev: rebuild frontend only, then Go build (assumes embed dir exists)
quick:
	cd frontend && npm run build
	rm -rf $(EMBED_DIR)
	cp -r frontend/dist $(EMBED_DIR)
	go build -o $(BINARY) ./cmd/server
