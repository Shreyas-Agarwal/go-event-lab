.PHONY: fmt lint test benchmark

fmt:
	goimports -w .

lint:
	golangci-lint run

test:
	go test ./... -v

benchmark:
	go test ./... -bench=. -benchmem