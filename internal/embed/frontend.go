package embed

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist/*
var frontendFS embed.FS

// Handler returns an http.Handler that serves the embedded frontend.
func Handler() http.Handler {
	dist, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(dist))
}
