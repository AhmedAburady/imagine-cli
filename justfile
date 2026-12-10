# Git commands
mod git

# Site (site/): imagine-cli.com, the landing page and docs
mod site

# List every recipe.
[default]
list:
  @just --list

# Install everything a fresh checkout needs: Go modules, and the web/ and site/ packages.
setup: go-install web-install site::install

# Download the Go modules.
go-install:
  go mod download

# Install Dev
install:
  go install -ldflags "-X main.version=dev" ./cmd/imagine

# Build binary
build:
  go build -ldflags "-X main.version=dev" -o imagine ./cmd/imagine 2>&1

# Run the Go tests.
test:
  go test ./...

# Lint the Go code.
lint:
  golangci-lint run ./...

# Check everything a release checks: Go, the web app and the site.
check: test lint web-check site::check site::test

# Install the web app's packages.
[working-directory: 'web']
web-install:
  bun install

# Run the web app's dev server (see web/AGENTS.md to point a session at it).
[working-directory: 'web']
web-dev:
  bun run dev

# Format-check, lint and typecheck the web app, and run its tests.
[working-directory: 'web']
web-check:
  bun run check
  bun run test

# Build the web app into internal/webui/dist, which the binary embeds.
[working-directory: 'web']
web-build:
  bun run build

# Build release artifacts locally into dist/, without publishing.
release-snapshot:
  go run github.com/goreleaser/goreleaser/v2@latest release --snapshot --clean --skip=publish
