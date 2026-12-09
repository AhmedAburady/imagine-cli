# List every recipe.
[default]
list:
  @just --list site

# Install dependencies.
[working-directory: 'site']
install:
  bun install

# Run the dev server on :3000.
[working-directory: 'site']
dev:
  bun run dev

# Build the Worker into .cloudflare/output/.
[working-directory: 'site']
build:
  bun run build

# Serve the built Worker in workerd, as deployed.
[working-directory: 'site']
preview: build
  bun run preview

# Build and deploy to Cloudflare Workers.
[working-directory: 'site']
deploy:
  bun run deploy

# Format-check, lint and typecheck with Vite+.
[working-directory: 'site']
check:
  bun run check

# Format and fix what Vite+ can, then lint and typecheck.
[working-directory: 'site']
fix:
  bun run fix

# Test: unit tests and the deployed Worker over HTTP.
[working-directory: 'site']
test:
  bun run test

# Update every package to its latest version, then point the Vite+ overrides at the versions it now bundles.
[working-directory: 'site']
update:
  bun update --latest
  bun pm pkg set overrides.vite="$(bun -p 'require("./package.json").devDependencies.vite')" overrides.vitest="$(bun -p 'require("./node_modules/vite-plus/package.json").dependencies.vitest')"
  bun install
