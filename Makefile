SDK_SOURCE ?= .upstream

.PHONY: generate check-generated check test example

generate:
	go run ./cmd/sdkgen -source "$(SDK_SOURCE)"

check-generated:
	go run ./cmd/sdkgen -source "$(SDK_SOURCE)" -check

check:
	go mod tidy -diff
	@unformatted=$$(find . -type d -name '.*' ! -name . -prune -o -type f -name '*.go' -exec gofmt -l {} +) || exit 1; \
	if [ -n "$$unformatted" ]; then echo "$$unformatted"; exit 1; fi
	go build -mod=readonly ./...
	go vet ./...
	$(MAKE) test

test:
	go test -race -count=1 ./...

example:
	go run ./examples/quickstart
	go run ./examples/auth
	go run ./examples/order
	go run ./examples/webhook
