// Package recipes holds imagine's official recipes, one YAML file each. The
// binary embeds them, and `imagine recipe update` downloads this folder from
// the repository, so a recipe added here reaches users without a release.
package recipes

import "embed"

// FS is every official recipe, by file name (depth.yaml).
//
//go:embed *.yaml
var FS embed.FS
