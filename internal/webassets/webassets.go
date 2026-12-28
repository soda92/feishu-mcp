// Package webassets embeds the built Svelte dashboard into the Go binary.
package webassets

import (
	"embed"
	"io/fs"
)

//go:embed static
var content embed.FS

func FS() (fs.FS, error) {
	return fs.Sub(content, "static")
}
