// Package builtin holds the built-in themes MyTieZ ships with, laid out as
// themes/<id>/theme.json matching the user themes directory layout.
package builtin

import "embed"

// FS holds the built-in theme manifests.
//
//go:embed themes
var FS embed.FS
