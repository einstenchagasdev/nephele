.PHONY: fmt vet test invariants zizmor-pedantic verify build double-build clean

VERSION ?= 0.0.0
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
LDFLAGS := -s -w -buildid= -X main.version=$(VERSION) -X main.commit=$(COMMIT)

fmt:
	@unformatted=$$(gofmt -l cmd internal); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files:"; echo "$$unformatted"; exit 2; \
	fi

vet:
	go vet ./...

test:
	go test -race -count=1 ./...

invariants:
	./scripts/check-invariants.sh

zizmor-pedantic:
	zizmor --offline --persona=pedantic --no-ignores .github/workflows

verify: fmt vet test invariants

build:
	@mkdir -p dist
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="$(LDFLAGS)" -o dist/nephele ./cmd/nephele

double-build:
	@mkdir -p dist
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="$(LDFLAGS)" -o dist/nephele.build1 ./cmd/nephele
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="$(LDFLAGS)" -o dist/nephele.build2 ./cmd/nephele
	@h1=$$(sha256sum dist/nephele.build1 | awk '{print $$1}'); \
	h2=$$(sha256sum dist/nephele.build2 | awk '{print $$1}'); \
	echo "build1 SHA-256: $$h1"; \
	echo "build2 SHA-256: $$h2"; \
	if [ "$$h1" != "$$h2" ]; then echo "Double-build reproducibility FAILED" >&2; exit 1; fi; \
	echo "[OK] Double-build SHA-256 identity verified"; \
	rm -f dist/nephele.build1 dist/nephele.build2

clean:
	rm -rf dist
