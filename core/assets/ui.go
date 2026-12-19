//go:build web

package assets

import (
	"embed"
	"io/fs"
)

const Embedded = true

var FS = mustSub(build, "build")

//go:embed all:build
var build embed.FS

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
