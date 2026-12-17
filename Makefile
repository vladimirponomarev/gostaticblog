GO ?= go

.PHONY: all build test race vet fmt gofmt-check fix check clean

all: check build

build:
	$(GO) build ./...

test:
	$(GO) test -count=1 ./...

race:
	$(GO) test -race -count=1 ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

# gofmt-check fails when a file is not gofmt-clean, without rewriting it.
gofmt-check:
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then echo "gofmt would change:"; echo "$$files"; exit 1; fi

# fix applies the current modernizers; it prints a diff when the code is stale.
fix:
	$(GO) fix ./...

check: gofmt-check vet test

clean:
	$(GO) clean ./...
	rm -rf examples/blog/output
