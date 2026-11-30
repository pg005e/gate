.PHONY: test test-unit test-int lint run

# staticcheck must stay on a release that supports the Go 1.24 toolchain
# (v0.7.0+ requires Go 1.25).
STATICCHECK_VERSION ?= v0.6.1

test: test-unit test-int

test-unit:
	go test -race ./...

test-int:
	go test -race -count=1 -tags=integration ./...

lint:
	go vet ./... && go run honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) ./...

run:
	go run ./cmd/gate
