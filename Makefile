.PHONY: fmt lint test benchmark clean

fmt:
go fmt ./...

lint:
golangci-lint run

test:
go test ./... -v

benchmark:
go test ./... -bench=. -benchmem

clean:
rm -rf bin/
rm -f *.prof
rm -f *.pprof
rm -f coverage.out
