.PHONY: run dev test

run:
	go run ./cmd/forum

dev: run

test:
	go test ./...
	go vet ./...
