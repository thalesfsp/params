###
# Params.
###

PROJECT_FULL_NAME := params
GO := mise exec -- go
CI_TARGETS := lint test coverage

.NOTPARALLEL:

default: ci

###
# Entries.
###

ci: $(CI_TARGETS)

coverage: test
	@$(GO) tool cover -func=coverage.out && echo "Coverage OK"

deps:
	@mise install

doc:
	@echo "Open localhost:6060/pkg/github.com/thalesfsp/$(PROJECT_FULL_NAME)/ in your browser\n"
	@$(GO) run golang.org/x/tools/cmd/godoc@v0.52.0 -http :6060

lint:
	@mise exec go@1.27.4 -- golangci-lint run --allow-serial-runners --timeout 10m -v -c .golangci.yml && echo "Lint OK"

test:
	@ENVIRONMENT="testing" $(GO) test -timeout 30s -short -v -race -cover -coverprofile=coverage.out ./... && echo "Test OK"

.PHONY: ci \
	coverage \
	deps \
	doc \
	lint \
	test
