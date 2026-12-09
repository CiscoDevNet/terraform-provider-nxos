default: test

# Load environment variables from .env file if it exists
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Run acceptance tests across all devices and versions
# Usage: make test [NAME="Definition Name"] [DEBUG=1] [DELETION_POLICIES=1]
.PHONY: test
test: test-10-5-6 test-10-6-4
	@echo ""
	@echo "All multi-device tests completed!"

# Test against NX-OS 10.5.6
# Usage: make test-10-5-6 [NAME="Definition Name"] [DEBUG=1] [DELETION_POLICIES=1]
.PHONY: test-10-5-6
test-10-5-6:
	@$(MAKE) --no-print-directory run-acc-tests VERSION=10.5.6 URL_VAR=NXOS_10_5_6_URL NXOS_URL="$(NXOS_10_5_6_URL)" LOG=test-output-10-5-6.log

# Test against NX-OS 10.6.4
# Usage: make test-10-6-4 [NAME="Definition Name"] [DEBUG=1] [DELETION_POLICIES=1]
.PHONY: test-10-6-4
test-10-6-4:
	@$(MAKE) --no-print-directory run-acc-tests VERSION=10.6.4 URL_VAR=NXOS_10_6_4_URL NXOS_URL="$(NXOS_10_6_4_URL)" LOG=test-output-10-6-4.log

# Internal: run acceptance tests against a single device
# Requires VERSION, URL_VAR, NXOS_URL and LOG to be passed by the caller.
# NAME must be a definition name (e.g., "BGP", "Loopback Interface") matching the name: field in gen/definitions/*.yaml
.PHONY: run-acc-tests
run-acc-tests:
	@echo "========================================="
	@echo "Testing against NX-OS $(VERSION)..."
	@echo "========================================="
	@if [ -z "$(NXOS_URL)" ]; then \
		echo "SKIPPED: $(URL_VAR) is not configured"; \
		echo "To enable this test, configure $(URL_VAR) in your .env file"; \
	else \
		TEST_NAME=""; \
		if [ -n "$(NAME)" ]; then \
			MATCH=$$(grep -il '^name: $(NAME)$$' gen/definitions/*.yaml | head -1); \
			if [ -n "$${MATCH}" ]; then \
				DEFNAME=$$(grep -i -m1 -h '^name: $(NAME)$$' "$${MATCH}" | sed 's/^name: //'); \
				CAMEL=$$(echo "$${DEFNAME}" | awk '{for(i=1;i<=NF;i++) $$i=toupper(substr($$i,1,1)) substr($$i,2)} 1' | tr -d ' '); \
				TEST_NAME="^TestAcc$${CAMEL}Resource(_|$$)"; \
				echo "Resolved definition '$(NAME)' to test pattern: $${TEST_NAME}"; \
			else \
				echo "ERROR: No definition found matching '$(NAME)' in gen/definitions/*.yaml"; \
				exit 1; \
			fi; \
		fi; \
		$(if $(DEBUG),echo "Debug mode enabled - logs will be written to $(LOG)";) \
		if [ -n "$${TEST_NAME}" ]; then echo "Running tests matching: $${TEST_NAME}"; fi; \
		TF_ACC=1 \
		$(if $(DELETION_POLICIES),NXOS_TEST_DELETION_POLICIES=1) \
		$(if $(DEBUG),TF_LOG=Trace) \
		go test -v $${TEST_NAME:+-run "$${TEST_NAME}"} $(TESTARGS) -count 1 -timeout 120m ./internal/provider $(if $(DEBUG),2>&1 | tee $(LOG)); \
	fi

# Update all files from a single definition
# Usage: make gen NAME="Logging"
# NAME: The name of the definition, e.g. "Logging"
.PHONY: gen
gen:
	go run ./gen/generator.go "$(NAME)"
	go run golang.org/x/tools/cmd/goimports -w internal/provider/
	terraform fmt -recursive ./examples/
	go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name terraform-provider-nxos
	go run gen/docs_postprocess.go

# Preview unreleased changelog entries from .changelog/ fragments
.PHONY: changelog-preview
changelog-preview:
	go run ./gen/changelog.go preview

# Finalize a release: collect changelog fragments into CHANGELOG.md and regenerate
# Usage: make release VERSION=X.Y.Z
.PHONY: release
release:
	@if [ -z "$(VERSION)" ]; then echo "Usage: make release VERSION=X.Y.Z"; exit 1; fi
	go run ./gen/changelog.go release $(VERSION)
	$(MAKE) gen
