BINARY=datanexus
VERSION?=0.1.0
GOFLAGS=-ldflags "-X github.com/ijshd7/datanexus/cmd.Version=$(VERSION)"

.PHONY: build test clean run

build:
	go build $(GOFLAGS) -o $(BINARY) .

test:
	go test ./... -v

clean:
	rm -f $(BINARY)
	go clean

run: build
	./$(BINARY)
