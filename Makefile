all: setup build

include ./mkfiles/*.mk

.PHONY: setup
setup:
	@aqua i && mise i

.PHONY: build
build: go-build licenses

# Match the platform currently published by _build-images.yaml.
.PHONY: licenses
licenses:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go-licenses check ./cmd/server --ignore github.com/air-hand-org/jobdeck-demo --disallowed_types=forbidden,unknown
	@set -eu; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go-licenses save ./cmd/server --ignore github.com/air-hand-org/jobdeck-demo --save_path "$$tmp/full"; \
	find "$$tmp/full" -type f ! \( -iname LICENSE -o -iname LICENSE.txt -o -iname LICENSE_list -o -iname NOTICE -o -iname NOTICE.txt -o -iname COPYING -o -iname PATENTS -o -iname COPYRIGHT \) -delete; \
	find "$$tmp/full" -depth -type d -empty -delete; \
	rm -rf third_party/licenses/linux-amd64; \
	mv "$$tmp/full" third_party/licenses/linux-amd64

.PHONY: fmt
fmt: go-fmt

.PHONY: lint
lint: go-lint

.PHONY: check-clean
check-clean:
	@git status --short
	@test -z "$$(git status --porcelain)"

.PHONY: test
test: go-test

.PHONY: test-race
test-race: go-test-race
