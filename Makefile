# Set the current directory for the application
APP_DIR := apps/gaia
LIBS_DIR := libs

# Protobuf directories and files
PROTO_DIR := proto
PROTO_FILE := $(PROTO_DIR)/gaia.proto
PROTO_CLIENT_FILE := $(PROTO_DIR)/gaia-client.proto

# Go binaries and output paths
GO_BIN_DIR := bin
GAIA_BIN_NAME := gaia
GO_OS_LIST := linux darwin windows
GO_ARCH_LIST := amd64 arm64

VERSION_PKG := github.com/stain-win/gaia/apps/gaia/cmd
DAEMON_PKG := github.com/stain-win/gaia/apps/gaia/daemon

# The docs host (D-03): the site's base URL and the host `gaia doctor` prints in
# remediation.docs_url. Empty means "use the compiled default"
# (daemon.DefaultDocsHost). Set it in the environment or on the command line:
#   make build DOCS_HOST=https://docs.example.test
# Taken verbatim: $(value) stops make from expanding a $(...) inside a value
# that came from the environment or the command line, before any check runs.
override DOCS_HOST := $(value DOCS_HOST)

GIT_VERSION := $(shell git describe --tags --always --dirty)
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# The version values come from git (a tag name may hold `$(...)` or backticks),
# so they reach the shell through the environment and are referenced as shell
# variables. Make must never paste them into a recipe line.
build cross-build: export GAIA_BUILD_VERSION := $(GIT_VERSION)
build cross-build: export GAIA_BUILD_COMMIT := $(GIT_COMMIT)
build cross-build: export GAIA_BUILD_DATE := $(BUILD_DATE)
# DOCS_HOST reaches the shell the same way: through the environment, never
# pasted into a recipe line, and checked before anything uses it.
build cross-build docs-image: export DOCS_HOST := $(DOCS_HOST)

# Go's -ldflags parser has no escape for a quote, so a quote in the version
# could still end the -X value early. Fail closed on anything but the plain
# characters git describe produces for ordinary tags.
CHECK_BUILD_VERSION = case "$$GAIA_BUILD_VERSION$$GAIA_BUILD_COMMIT$$GAIA_BUILD_DATE" in \
	''|*[!A-Za-z0-9._+/:-]*) echo "error: unsafe characters in git version '$$GAIA_BUILD_VERSION'; refusing to build" >&2; exit 1;; esac

# A non-empty DOCS_HOST must be a bare https origin: "https://", a host name of
# letters, digits, dots and hyphens, an optional :port, and nothing else (no
# path, query, fragment, userinfo, whitespace, quote or shell metacharacter).
# The glob rejects every other character first, so the single-line grep below
# cannot be fooled by a newline. The value is not echoed back. The same
# expression is in the release workflow and in daemon.docsHostPattern.
CHECK_DOCS_HOST = case "$$DOCS_HOST" in \
	'') ;; \
	*[!A-Za-z0-9.:/-]*) echo "error: DOCS_HOST must be a bare https origin such as https://docs.example.test; refusing to build" >&2; exit 1;; \
	*) printf '%s\n' "$$DOCS_HOST" | grep -Eq '^https://[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]{1,5})?$$' || { echo "error: DOCS_HOST must be a bare https origin such as https://docs.example.test; refusing to build" >&2; exit 1; };; esac

# The -X flag for the docs host, added only when DOCS_HOST is non-empty. It is
# a shell expansion, so make never sees the value.
DOCS_HOST_LDFLAG = $${DOCS_HOST:+-X '$(DAEMON_PKG).docsURLHost=$$DOCS_HOST'}

LDFLAGS := -s -w \
	-X '$(VERSION_PKG).version=$$GAIA_BUILD_VERSION' \
	-X '$(VERSION_PKG).gitCommit=$$GAIA_BUILD_COMMIT' \
	-X '$(VERSION_PKG).buildDate=$$GAIA_BUILD_DATE'

# --- Commands ---

.PHONY: all build protoc clean test cross-build protoc-client-go protoc-client-rust protoc-client-js proto-generate proto-check-drift rehearse-client-break build-js-client docker-dev docs-generate docs-check-drift docs-site docs-page-dates docs-image docs-up docs-down docs-verify docs-verify-search guide-binary help

# Default command to run everything
all: protoc build

# Show help
help:
	@echo "Gaia Makefile - Available Targets:"
	@echo ""
	@echo "  make all              - Build protobuf and Gaia binary"
	@echo "  make build            - Build Gaia binary"
	@echo "  make test             - Run all tests"
	@echo "  make protoc           - Compile protobuf files"
	@echo "  make proto-generate   - Regenerate every file that comes from a .proto (Go, Rust, JS copies)"
	@echo "  make proto-check-drift - Regenerate them and fail if one differs from what is committed"
	@echo "  make rehearse-client-break - Break the wire format in a clone and check that the guide runs and the waiver react (slow)"
	@echo "  make cross-build      - Build for multiple platforms"
	@echo "  make clean            - Remove build artifacts"
	@echo ""
	@echo "Client Libraries:"
	@echo "  make build-js-client  - Build JavaScript/TypeScript client"
	@echo "  make protoc-client-go - Generate Go client proto"
	@echo "  make protoc-client-js - Copy proto for JS client"
	@echo ""
	@echo "Documentation:"
	@echo "  make docs-generate    - Regenerate the committed reference docs under apps/docs"
	@echo "  make docs-check-drift - Regenerate the reference and fail if apps/docs differs from what is committed"
	@echo "  make docs-site        - Install pinned dependencies and build the static docs site"
	@echo "  make docs-image       - Build the docs container image (gaia-docs:local)"
	@echo "  DOCS_HOST=https://...  - Docs host for build, cross-build and docs-image (bare https origin; empty = built-in default)"
	@echo "  make docs-up          - Build and start the docs container on 127.0.0.1:8080"
	@echo "  make docs-verify      - Check the running docs container over HTTP"
	@echo "  make docs-verify-search - Check the running docs container's search box in headless Chrome"
	@echo "  make docs-down        - Stop the docs container"
	@echo "  make guide-binary     - Build bin/guide/gaia-<os>-<arch> stamped with the tag in apps/docs/data/release.yaml (the binary the guide runner substitutes for the download step)"
	@echo ""
	@echo "Release:"
	@echo "  make release-pins VERSION=x.y.z - Before tagging a release, point the guides, example downloads, skills and Ansible inventories at it"
	@echo ""
	@echo "Other:"
	@echo "  make debug_build      - Build bin/gaia-debug for a debugger, without optimizations"
	@echo ""

# Point the guides, the example downloads, the Ansible inventories and
# apps/docs/data/release.yaml at the release you are about to tag. A language
# skill that changes gets a new patch version. VERSION has no leading "v".
release-pins:
	@bash scripts/set-release-pins.sh "$(VERSION)"

# Regenerate the committed reference docs (CLI pages, generated/site.json) from
# the Cobra tree. Output is deterministic; CI regenerates and diffs it.
docs-generate:
	cd $(APP_DIR) && go run ./tools/gen-docs --docs-dir ../docs --proto-dir ../../$(PROTO_DIR) --libs-dir ../../libs

# Drift gate (REF-04, D-16): regenerate, then fail if any file under apps/docs is
# modified, deleted or new. Silent on success; names every file and the fix on
# failure. The same script runs in the docs-drift CI job. It never commits.
docs-check-drift:
	@bash scripts/check-docs-drift.sh

# Build the static docs site (out/ and build/Caddyfile) with the pinned toolchain.
docs-site:
	npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build

# The git dates of the docs pages, for the image build, which has no git history.
# A shallow clone has no usable dates; the pages then show none.
docs-page-dates:
	@if [ "$$(git rev-parse --is-shallow-repository 2>/dev/null)" = false ]; then \
		git -C apps/docs -c core.quotepath=off log '--format=date %cs' --name-only --relative -- content > apps/docs/page-dates.log; \
	else : > apps/docs/page-dates.log; fi

# Build the docs container image on its own (docs-up builds it too).
# The version and commit reach docker through the environment, never through the
# command text: a git tag name can contain shell metacharacters, and make would
# paste $(GIT_VERSION) into the shell line.
docs-image: export DOCS_VERSION := $(GIT_VERSION)
docs-image: export DOCS_COMMIT := $(GIT_COMMIT)
docs-image: docs-page-dates
docs-image:
	@$(CHECK_DOCS_HOST)
	docker build -f deploy/docker/Dockerfile.docs --build-arg DOCS_VERSION --build-arg DOCS_COMMIT --build-arg DOCS_HOST -t gaia-docs:local .

# Run the docs container locally, bound to 127.0.0.1 only.
docs-up: docs-page-dates
docs-up:
	docker compose -f deploy/docker/docker-compose.docs.yml up -d --build --wait

docs-down:
	docker compose -f deploy/docker/docker-compose.docs.yml down

# Fetch and check the running docs container (run docs-up first).
docs-verify:
	node apps/docs/scripts/verify-site.mjs http://127.0.0.1:$${DOCS_PORT:-8080}

# Paste an error into the search box of the running container, in headless
# Chrome (run docs-up first). CHROME_PATH names a browser outside the usual place.
docs-verify-search:
	node apps/docs/scripts/verify-search.mjs http://127.0.0.1:$${DOCS_PORT:-8080}

# The binary the guide runner (apps/docs/scripts/run-guide.mjs) substitutes for a
# page's download step (D-11). Stamped with the release tag the guides are
# written for (apps/docs/data/release.yaml, leading `v` removed) so the page's
# `./gaia version` check passes verbatim. The tag reaches the shell through the
# environment and is checked with the CHECK_BUILD_VERSION character rule; make
# never pastes it into a recipe line.
GUIDE_RELEASE_FILE := apps/docs/data/release.yaml
GUIDE_GOOS := $(shell go env GOOS)
GUIDE_GOARCH := $(shell go env GOARCH)
guide-binary: export GAIA_BUILD_VERSION := $(shell sed -n 's/^tag:[[:space:]]*v\{0,1\}\([^[:space:]]*\)[[:space:]]*$$/\1/p' $(GUIDE_RELEASE_FILE))
guide-binary: export GAIA_BUILD_COMMIT := guide
guide-binary: export GAIA_BUILD_DATE := guide
guide-binary:
	@$(CHECK_BUILD_VERSION)
	@mkdir -p $(GO_BIN_DIR)/guide
	@# CGO_ENABLED=0 as in .goreleaser.yaml: a native Linux build would otherwise link
	@# against glibc and fail to start (exit 127) in the guides' Alpine image.
	cd $(APP_DIR) && CGO_ENABLED=0 go build -ldflags="-X '$(VERSION_PKG).version=$$GAIA_BUILD_VERSION'" -o ../../$(GO_BIN_DIR)/guide/$(GAIA_BIN_NAME)-$(GUIDE_GOOS)-$(GUIDE_GOARCH) ./main.go

# Build the JavaScript/TypeScript client library
build-js-client: protoc-client-js
	@echo "Building JavaScript/TypeScript client library..."
	cd $(LIBS_DIR)/js && npm install && npm run build
	@echo "✓ JavaScript/TypeScript client library built successfully!"

protoc-client-go:
	@echo "Compiling client protobuf files for Go..."
	@# The output directory is the root of the Go module (libs/go).
	@# The 'module' option tells protoc the Go module path, so it can correctly map
	@# the go_package to a directory structure within the output dir.
	protoc --proto_path=$(PROTO_DIR) \
	       --go_out=$(LIBS_DIR)/go \
	       --go-grpc_out=$(LIBS_DIR)/go \
	       --go_opt=module=github.com/stain-win/gaia/libs/go \
	       --go-grpc_opt=module=github.com/stain-win/gaia/libs/go \
	       $(PROTO_CLIENT_FILE)

protoc-client-rust:
	@echo "Compiling client protobuf files for Rust..."
	mkdir -p $(LIBS_DIR)/rust
	protoc --proto_path=$(PROTO_DIR) --rust_out=$(LIBS_DIR)/rust $(PROTO_CLIENT_FILE)

protoc-client-js:
	@echo "Copying client protobuf files for JavaScript/TypeScript..."
	@echo "Note: The JS/TS client uses @grpc/proto-loader for dynamic proto loading"
	mkdir -p $(LIBS_DIR)/js/proto
	cp $(PROTO_CLIENT_FILE) $(LIBS_DIR)/js/proto/
	@echo "Proto file copied to $(LIBS_DIR)/js/proto/"
	@echo "Run 'cd $(LIBS_DIR)/js && npm install && npm run build' to build the client library"

# Compile the .proto files into Go code
protoc:
	@echo "Compiling protobuf files..."
	protoc --proto_path=$(PROTO_DIR) --go_out=$(APP_DIR)/proto --go-grpc_out=$(APP_DIR)/proto --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative $(PROTO_FILE)

# Every file that comes from a .proto, regenerated: the daemon's and the Go
# library's code, the .proto copies of the JS and Rust libraries, and the Rust
# bindings. Commit the result. Needs protoc, the two Go plugins, cargo and jq;
# the versions are the ones at the top of scripts/check-proto-drift.sh.
proto-generate: protoc protoc-client-go protoc-client-js
	cp $(PROTO_CLIENT_FILE) $(LIBS_DIR)/rust/proto/
	bash scripts/regenerate-rust-proto.sh

# Proto drift gate (D-05): regenerate, then fail if a generated file differs from
# the index. Silent on success. The same script runs in the proto-drift CI job.
proto-check-drift:
	@bash scripts/check-proto-drift.sh

# Break the wire format on purpose, in a clone of the current commit, and check
# that the Go guide runs catch it and that a client waiver covers it. A manual
# tool, not a CI job: four full guide runs. Run it before trusting a change to
# the guide runner, the client swap or the waiver.
rehearse-client-break:
	@bash scripts/rehearse-client-break.sh

# Build the application for the current OS
build: protoc
	@echo "Building Gaia for $(shell go env GOOS)/$(shell go env GOARCH)..."
	@$(CHECK_BUILD_VERSION)
	@$(CHECK_DOCS_HOST)
	cd $(APP_DIR) && go build -ldflags="$(LDFLAGS) $(DOCS_HOST_LDFLAG)" -o ../../$(GO_BIN_DIR)/$(GAIA_BIN_NAME) ./main.go

# Run tests
test:
	@echo "Running tests..."
	cd $(APP_DIR) && go test ./...

# Cross-compile for multiple platforms
cross-build: protoc
	@echo "Cross-compiling Gaia..."
	@$(CHECK_BUILD_VERSION)
	@$(CHECK_DOCS_HOST)
	@mkdir -p $(GO_BIN_DIR)/cross-build
	@for GOOS in $(GO_OS_LIST); do \
		for GOARCH in $(GO_ARCH_LIST); do \
			if [ "$$GOOS" = "windows" ]; then \
				BIN_SUFFIX=".exe"; \
			else \
				BIN_SUFFIX=""; \
			fi; \
			echo "--> Building for $$GOOS/$$GOARCH..."; \
			GOOS=$$GOOS GOARCH=$$GOARCH go build -ldflags="-X '$(VERSION_PKG).version=$$GAIA_BUILD_VERSION' $(DOCS_HOST_LDFLAG)" -o $(GO_BIN_DIR)/cross-build/$(GAIA_BIN_NAME)-$$GOOS-$$GOARCH$(BIN_SUFFIX) $(APP_DIR)/main.go; \
		done; \
	done

# Clean up build artifacts. Only build output: libs/rust and libs/js hold
# hand-written source, and libs/go/proto is committed.
clean:
	@echo "Cleaning up build artifacts..."
	rm -f $(GO_BIN_DIR)/$(GAIA_BIN_NAME)
	rm -rf $(GO_BIN_DIR)/cross-build
	rm -rf $(APP_DIR)/proto/*.pb.go
	rm -rf $(LIBS_DIR)/rust/target
	rm -rf $(LIBS_DIR)/js/dist

debug_build:
	@echo "Building Gaia with debug flags..."
	cd $(APP_DIR) && go build -gcflags="all=-N -l" -o ../../$(GO_BIN_DIR)/$(GAIA_BIN_NAME)-debug ./main.go

# Build and run the dev Docker image (unsafe mode, not for production)
docker-dev:
	@echo "Building Gaia dev Docker image..."
	docker build -f deploy/docker/Dockerfile.dev -t gaia:dev .
	@echo "Starting Gaia dev container on port 50051..."
	docker run --rm -p 50051:50051 gaia:dev
