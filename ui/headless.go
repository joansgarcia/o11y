//go:build !ui

package ui

import "embed"

const Embedded = false

var FS = mustSub(headless, "headless")

//go:embed headless
var headless embed.FS
