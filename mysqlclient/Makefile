all: 

.PHONY: dev
dev: ## run dev on local
	go run .

.PHONY: lint
lint: lint ## Lint the files
	@echo run lint...
	@bash ./lint.sh

.PHONY: locallint
locallint: ## Lint the files
	go mod tidy
	go mod vendor
	go fmt ./...
	make lint