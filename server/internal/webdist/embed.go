// Package webdist embeds the front end, copied to dist/ by make build.
package webdist

import "embed"

// FS holds dist/, empty until the front end is built.
//
//go:embed all:dist
var FS embed.FS
