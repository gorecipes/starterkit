.PHONY: run build test clean run-build watch init tidy

BINARY_NAME=starterkit
MODULE_NAME=github.com/gorecipes/starterkit

run:
	go run main.go

init:
	go mod init $(MODULE_NAME)
	$(MAKE) tidy

tidy:
	go mod tidy

build:
	go build -o $(BINARY_NAME) main.go

test:
	go test -v ./...

clean:
	rm -f $(BINARY_NAME)

run-build: build
	./$(BINARY_NAME)

watch:
	air
