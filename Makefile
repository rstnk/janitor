.PHONY: test lint modernize

test:
	go test ./... -count=1

lint:
	golangci-lint run ./...

modernize:
	go run golang.org/x/tools/go/analysis/passes/modernize/cmd/modernize@latest ./...
