//go:build !ui

package ui

import "embed"

const Embedded = false

//go:embed index.html
var FS embed.FS
