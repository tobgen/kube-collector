.PHONY: build test lint clean run

BINARY := bin/kube-collector
VERSION := 0.1.0

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY) .

test:
	go test ./... -v

lint:
	go vet ./...

clean:
	rm -f $(BINARY)

run: build
	./$(BINARY)
