//go:build ui

package ui

import "embed"

const Embedded = true

var FS = mustSub(build, "build")

//go:embed all:build
var build embed.FS
