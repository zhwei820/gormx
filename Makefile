GO ?= go
DIALECT ?= sqlite

.PHONY: test test-root test-integration test-dialects vet

# Root module and the tests/ integration suite on sqlite; no services needed.
test: test-root test-integration

test-root:
	$(GO) test -count=1 ./...

test-integration:
	cd tests && GORM_DIALECT=$(DIALECT) $(GO) test -count=1 ./...

# Every dialect, starting the databases with docker compose; see tests/tests_all.sh.
test-dialects:
	./tests/tests_all.sh

vet:
	$(GO) vet ./...
	cd tests && $(GO) vet ./...
