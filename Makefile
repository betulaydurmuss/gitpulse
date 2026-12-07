BIN     := bin/gitpulse
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
REPO    ?= .

.PHONY: build test lint demo serve report docker clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/gitpulse

test:
	go test -race ./...

lint:
	golangci-lint run ./...

demo: build
	$(BIN) serve -demo

serve: build
	$(BIN) serve $(REPO)

report: build
	$(BIN) analyze -format markdown $(REPO)

docker:
	docker build --build-arg VERSION=$(VERSION) -t gitpulse:$(VERSION) .

clean:
	rm -rf bin dist
