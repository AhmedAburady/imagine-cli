# Git commands
mod git


# Install Dev
install:
  go install -ldflags "-X main.version=dev" ./cmd/imagine

# Build binary
build:
  go build -ldflags "-X main.version=dev" -o imagine ./cmd/imagine 2>&1
# Web UI (web/): the Start app the binary embeds. Rebuild and commit
# internal/webui/dist after changing it.

# Install the web app's packages.
web-install:
  cd web && bun install

# Run the web app's dev server (see web/AGENTS.md to point a session at it).
web-dev:
  cd web && bun run dev

# Format-check, lint and typecheck the web app, and run its tests.
web-check:
  cd web && bun run check && bun run test

# Build the web app into internal/webui/dist, which the binary embeds.
web-build:
  cd web && bun run build

# Site (site/): imagine-cli.com, the landing page and docs. Deployed by the
# release workflow; see site/AGENTS.md.

# Install the site's packages.
site-install:
  cd site && bun install

# Run the site's dev server on :3000.
site-dev:
  cd site && bun run dev

# Format-check, lint and typecheck the site, and test the built Worker.
site-check:
  cd site && bun run check && bun run test

# Build release artifacts locally into dist/, without publishing.
release-snapshot:
  go run github.com/goreleaser/goreleaser/v2@latest release --snapshot --clean --skip=publish
