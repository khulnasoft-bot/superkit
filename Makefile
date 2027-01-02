
# ==============================================================================
# Project Automation
# ==============================================================================

.DEFAULT_GOAL := help

SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

# ------------------------------------------------------------------------------
# Project configuration
# ------------------------------------------------------------------------------

PROJECT_NAME ?= $(notdir $(CURDIR))
VERSION := $(or $(shell git describe --dirty --always --tags 2>/dev/null),dev)

TEMP_DIR ?= ./.tmp
DIST_DIR ?= ./dist
SNAPSHOT_DIR ?= ./snapshot

CHANGELOG ?= CHANGELOG.md

# ------------------------------------------------------------------------------
# Tool versions
# ------------------------------------------------------------------------------

GOLICENSES_VERSION ?= v5.0.1
GOLANGCI_LINT_VERSION ?= v2.15.0
GOSIMPORTS_VERSION ?= latest
BENCHSTAT_VERSION ?= latest
TEMPL_VERSION ?= v0.3.1118

# ------------------------------------------------------------------------------
# Tool paths
# ------------------------------------------------------------------------------

TOOLS_DIR := $(abspath $(TEMP_DIR))

GOLANGCI_LINT := $(TOOLS_DIR)/golangci-lint
GOLICENSES := $(TOOLS_DIR)/golicenses
GOSIMPORTS := $(TOOLS_DIR)/gosimports
BENCHSTAT := $(TOOLS_DIR)/benchstat

LINT_CMD := $(GOLANGCI_LINT) run

# ------------------------------------------------------------------------------
# Quality gates
# ------------------------------------------------------------------------------

COVERAGE_THRESHOLD ?= 28
COVERAGE_FILE := $(TEMP_DIR)/unit-coverage-details.txt

# ------------------------------------------------------------------------------
# Terminal formatting
# ------------------------------------------------------------------------------

ifeq ($(NO_COLOR),)
  ifneq ($(TERM),dumb)
    BOLD  := $(shell printf '\033[1m')
    PURPLE := $(shell printf '\033[35m')
    GREEN := $(shell printf '\033[32m')
    CYAN  := $(shell printf '\033[36m')
    RED   := $(shell printf '\033[31m')
    RESET := $(shell printf '\033[0m')
  endif
endif

TITLE := $(BOLD)$(PURPLE)
SUCCESS := $(BOLD)$(GREEN)
INFO := $(BOLD)$(CYAN)
ERROR := $(BOLD)$(RED)

define title
	@printf '\n$(TITLE)==> $(1)$(RESET)\n'
endef

# ------------------------------------------------------------------------------
# Bootstrap
# ------------------------------------------------------------------------------

.PHONY: bootstrap
bootstrap: bootstrap-go bootstrap-tools ## Install Go dependencies and development tools
	$(call title,Bootstrap completed)

.PHONY: bootstrap-go
bootstrap-go: ## Download Go module dependencies
	$(call title,Downloading Go dependencies)
	go mod download

.PHONY: bootstrap-tools
bootstrap-tools: | $(TEMP_DIR) ## Install development tools locally
	$(call title,Installing development tools)

	GOBIN="$(TOOLS_DIR)" go install \
		golang.org/x/perf/cmd/benchstat@$(BENCHSTAT_VERSION)

	# Build golangci-lint using the local Go toolchain.
	GOBIN="$(TOOLS_DIR)" go install \
		github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

	# Install license checker.
	curl --fail --silent --show-error --location \
		https://raw.githubusercontent.com/khulnasoft/go-licenses/master/golicenses.sh \
		| bash -s -- -b "$(TOOLS_DIR)/" $(GOLICENSES_VERSION)

	GOBIN="$(TOOLS_DIR)" go install \
		github.com/rinchsan/gosimports/cmd/gosimports@$(GOSIMPORTS_VERSION)

$(TEMP_DIR):
	mkdir -p "$@"

.PHONY: check-tools
check-tools: ## Verify required development tools are installed
	@for tool in "$(GOLANGCI_LINT)" "$(GOLICENSES)" "$(GOSIMPORTS)"; do \
		if [[ ! -x "$$tool" ]]; then \
			printf '$(ERROR)Missing tool: %s$(RESET)\n' "$$tool"; \
			printf 'Run make bootstrap-tools\n'; \
			exit 1; \
		fi; \
	done

# ------------------------------------------------------------------------------
# Main workflows
# ------------------------------------------------------------------------------

.PHONY: all
all: static-analysis test ## Run all quality gates and tests
	@printf '\n$(SUCCESS)All checks passed!$(RESET)\n'

.PHONY: static-analysis
static-analysis: app-generate check-go-mod-tidy lint check-licenses ## Run all static analysis checks

.PHONY: test
test: unit app-test ## Run root and bootstrap application tests

# ------------------------------------------------------------------------------
# Static analysis
# ------------------------------------------------------------------------------

.PHONY: lint
lint: check-tools ## Run formatting and static analysis checks
	$(call title,Running linters)

	@files="$$(find . -type f -name '*.go' -not -name '*_templ.go' \
		-not -path './.git/*' \
		-not -path './.tmp/*' \
		-not -path './vendor/*' \
		-exec gofmt -l -s {} +)"; \
	if [[ -n "$$files" ]]; then \
		printf '$(ERROR)gofmt issues found:$(RESET)\n%s\n' "$$files"; \
		exit 1; \
	fi

	$(LINT_CMD)
	@cd bootstrap && $(GOLANGCI_LINT) run

	@diff="$$(git ls-files '*.go' | grep -v '_templ.go' | xargs $(GOSIMPORTS) -d)"; \
	if [[ -n "$$diff" ]]; then \
		printf '$(ERROR)gosimports issues found:$(RESET)\n%s\n' "$$diff"; \
		exit 1; \
	fi

	@files="$$(find . -type f -name '*:*' \
		-not -path './.git/*' -print)"; \
	if [[ -n "$$files" ]]; then \
		printf '$(ERROR)Unsupported filename characters:$(RESET)\n%s\n' "$$files"; \
		exit 1; \
	fi

.PHONY: format
format: check-tools ## Format Go source and tidy dependencies
	$(call title,Formatting source code)

	@git ls-files '*.go' | grep -v '_templ.go' | xargs gofmt -w -s
	@git ls-files '*.go' | grep -v '_templ.go' | xargs $(GOSIMPORTS) -w
	go mod tidy
	cd bootstrap && go mod tidy

.PHONY: lint-fix
lint-fix: format ## Automatically fix formatting and lint issues
	$(call title,Applying lint fixes)
	$(LINT_CMD) --fix
	@cd bootstrap && $(GOLANGCI_LINT) run --fix

.PHONY: check-go-mod-tidy
check-go-mod-tidy: ## Verify go.mod and go.sum are tidy
	$(call title,Checking Go module dependencies)
	@.github/scripts/go-mod-tidy-check.sh .
	@.github/scripts/go-mod-tidy-check.sh bootstrap
	@printf '$(SUCCESS)Go modules are tidy!$(RESET)\n'

.PHONY: check-licenses
check-licenses: check-tools ## Verify dependency license compliance
	$(call title,Checking license compliance)
	$(GOLICENSES) check ./...

# ------------------------------------------------------------------------------
# Testing
# ------------------------------------------------------------------------------

.PHONY: unit
unit: | $(TEMP_DIR) ## Run root Go unit tests with coverage
	$(call title,Running unit tests)

	go test -coverprofile="$(COVERAGE_FILE)" ./...

	@.github/scripts/coverage.py \
		$(COVERAGE_THRESHOLD) "$(COVERAGE_FILE)"

.PHONY: app-test
app-test: app-generate ## Run bootstrap application tests
	$(call title,Running application tests)
	cd bootstrap && go test ./...

.PHONY: bench
bench: ## Run root Go benchmarks
	$(call title,Running root benchmarks)
	go test -run='^$$' -bench=. -benchmem ./...

.PHONY: app-bench
app-bench: ## Run bootstrap application benchmarks
	$(call title,Running application benchmarks)
	cd bootstrap && go test -run='^$$' -bench=. -benchmem ./...

# ------------------------------------------------------------------------------
# Application
# ------------------------------------------------------------------------------

.PHONY: app-generate
app-generate: ## Generate Templ files
	$(call title,Generating Templ files)
	cd bootstrap && go run github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION) generate

.PHONY: app-build
app-build: app-generate ## Build bootstrap application for production
	$(call title,Building application)
	cd bootstrap && $(MAKE) build

.PHONY: app-dev
app-dev: ## Start bootstrap application development server
	$(call title,Starting development server)
	cd bootstrap && $(MAKE) dev

# ------------------------------------------------------------------------------
# Cleanup
# ------------------------------------------------------------------------------

.PHONY: clean
clean: ## Remove generated temporary and build artifacts
	$(call title,Cleaning generated artifacts)
	@root="$$(realpath "$(CURDIR)")"; \
	for dir in "$(TEMP_DIR)" "$(DIST_DIR)" "$(SNAPSHOT_DIR)"; do \
		path="$$(realpath -m "$$dir")"; \
		case "$$path" in \
			"$$root"/*) \
				rm -rf -- "$$path" ;; \
			*) \
				printf '$(ERROR)Refusing unsafe cleanup: %s$(RESET)\n' "$$path"; \
				exit 1 ;; \
		esac; \
	done

# ------------------------------------------------------------------------------
# Help
# ------------------------------------------------------------------------------

.PHONY: help
help: ## Display available commands
	@printf '\n$(TITLE)$(PROJECT_NAME) $(VERSION)$(RESET)\n\n'
	@printf '$(INFO)Available commands:$(RESET)\n\n'
	@awk 'BEGIN {FS = ":.*## "} \
		/^[a-zA-Z0-9_.-]+:.*## / { \
			printf "  $(CYAN)%-24s$(RESET) %s\n", $$1, $$2 \
		}' $(MAKEFILE_LIST)
	@printf '\n'
