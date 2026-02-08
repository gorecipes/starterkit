.PHONY: run build test clean run-build

BINARY_NAME=starterkit

run:
	go run main.go

build:
	go build -o $(BINARY_NAME) main.go

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME)

run-build: build
	./$(BINARY_NAME)
