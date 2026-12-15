GO ?= go
BINARY := agentic
SRC := ./cmd/agentic

.PHONY: all build run test lint fmt vet clean

all: build

build:
	$(GO) build -o $(BINARY) $(SRC)

run: build
	./$(BINARY)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

lint: vet
	@which golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || echo "golangci-lint not installed; skipping"

clean:
	rm -f $(BINARY)

PREFIX ?= /usr/local
MANDIR ?= $(PREFIX)/share/man

.PHONY: install-man
install-man:
	install -d "$(DESTDIR)$(MANDIR)/man1"
	install -m 0644 man/agentic.1 "$(DESTDIR)$(MANDIR)/man1/agentic.1"
