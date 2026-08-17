.PHONY: run test fmt vet migrate

run:
	go run ./cmd/api

test:
	go test ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

vet:
	go vet ./...

migrate:
	go run ./cmd/migrate
