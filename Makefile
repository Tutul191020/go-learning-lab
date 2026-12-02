.PHONY: help fmt vet test check clean

help: ## Show available commands
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

fmt: ## Format all Go files
	gofmt -w .

vet: ## Run go vet
	go vet ./...

test: ## Run all tests
	go test ./...

check: fmt vet test ## Format, vet, and test

clean: ## Remove coverage output
	rm -f coverage.out coverage.html