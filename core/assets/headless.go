//go:build !web

package assets

import "embed"

const Embedded = false

//go:embed index.html
var FS embed.FS
