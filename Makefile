.PHONY: build run dev clean generate test lint

BINARY := discoshot
PKG := ./cmd/discoshot

build:
	go build -o $(BINARY) $(PKG)

run: build
	./$(BINARY)

dev: clean run

clean:
	rm -f $(BINARY)

generate:
	go generate ./...

test:
	go test ./...

lint:
	golangci-lint run ./...
