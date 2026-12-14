// Package gopherbazaar embeds the web assets so the binary is self-contained.
package gopherbazaar

import "embed"

// WebFS contains HTML templates and static files.
//
//go:embed web/templates web/static
var WebFS embed.FS
