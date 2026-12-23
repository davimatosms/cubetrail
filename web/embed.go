// Package web embeds the built interface, so that CubeTrail is a single file.
package web

import (
	"embed"
	"io/fs"
)

// dist is filled by "npm run build". The .gitkeep, which Vite copies from public, lets the
// server compile before the first build.
//
//go:embed all:dist
var dist embed.FS

// Files returns the interface, without index.html when it was not built.
func Files() fs.FS {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // Only happens with an invalid path.
	}
	return files
}
