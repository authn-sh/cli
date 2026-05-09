.PHONY: build test lint vet snapshot clean

build:
	go build -o bin/authn .

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run

snapshot:
	goreleaser release --snapshot --clean

clean:
	rm -rf bin/ dist/
