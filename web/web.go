package web

import "io/fs"

// mustSub returns the subtree of fsys at dir, which the embed directive
// guarantees to exist.
func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
