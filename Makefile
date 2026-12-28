.PHONY: play verify

# Play with every contract open.
play:
	go run ./cmd/hack-for-hire -all

# Everything CI runs.
verify:
	@test -z "$$(gofmt -l .)" || { echo "needs gofmt:"; gofmt -l .; exit 1; }
	go mod tidy -diff
	go build ./...
	go vet ./...
	go test -race ./...
