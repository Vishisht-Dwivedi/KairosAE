BINARY_NAME=kairosd
.PHONYY: build run test clean

build:
	go build -o bin/$(BINARY_NAME) ./cmd/kairosd/

run:
	go run ./cmd/kairosd

test:
	go test ./...

clean: 
	rm -rf bin/
