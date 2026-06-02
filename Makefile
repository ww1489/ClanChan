.PHONY: build test run tidy

build:
	go build -buildvcs=false ./cmd/clanchan

test:
	go test -buildvcs=false ./...

run:
	go run ./cmd/clanchan server --config=configs/config.dev.yaml

tidy:
	go mod tidy
