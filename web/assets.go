// Package web embeds the entire browser client into the executable.
package web

import "embed"

//go:embed index.html css js icons.svg licenses.txt
var Assets embed.FS
