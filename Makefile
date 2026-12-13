.PHONY: run test fmt vet check

run:
	go run ./cmd/orders

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

check: fmt vet test
