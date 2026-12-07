TEST ?= ./...
GOLANGCI_LINT ?= golangci-lint
BINARY = terraform-provider-openstack

default: build

# Build the provider binary into the current directory.
build:
	go build -o $(BINARY)

# Install the provider binary into $GOPATH/bin.
install:
	go install

# Unit tests. Acceptance tests are skipped because TF_ACC is not set.
test:
	go test $(TEST) $(TESTARGS) -timeout=5m

# Acceptance tests against a real OpenStack cloud, for example:
#   make testacc TEST=./openstack TESTARGS="-run=TestAccComputeV2Keypair_basic -count=1"
testacc:
	TF_ACC=1 go test $(TEST) -v $(TESTARGS) -timeout 120m

# Check that every acceptance test belongs to exactly one CI suite.
check-suites:
	./scripts/check-suites.sh

vet:
	go vet ./...

lint:
	$(GOLANGCI_LINT) run

fmt:
	$(GOLANGCI_LINT) fmt

lint-markdown:
	markdownlint-cli2 --config .github/.markdownlint-cli2.jsonc

.PHONY: default build install test testacc check-suites vet lint fmt lint-markdown
