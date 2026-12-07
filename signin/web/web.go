// Package web holds the provider's pages: their templates and static
// files, embedded in the programs that serve them.
package web

import "embed"

// Files is the pages: the templates at the top and their files in static.
//
//go:embed *.html static
var Files embed.FS
