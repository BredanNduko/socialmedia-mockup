// Package static holds the files the pages load, built into the program.
package static

import "embed"

//go:embed *.css *.js *.woff2
var Files embed.FS
