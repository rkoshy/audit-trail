.PHONY: test
test:
	go test -v -race -coverprofile=coverage.out ./...

.PHONY: bench
bench:
	go test -bench=. -benchmem ./...

.PHONY: lint
lint:
	golangci-lint run

.PHONY: fmt
fmt:
	gofmt -s -w .

.PHONY: vet
vet:
	go vet ./...

.PHONY: coverage
coverage: test
	go tool cover -html=coverage.out

.PHONY: clean
clean:
	rm -f coverage.out
	go clean -testcache

.PHONY: check
check: fmt vet lint test
