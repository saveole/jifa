package static

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var staticFS embed.FS

// GetStaticFS returns the embedded filesystem for static files
func GetStaticFS() (http.FileSystem, error) {
	subFS, err := fs.Sub(staticFS, "dist")
	if err != nil {
		return nil, err
	}
	return http.FS(subFS), nil
}

// GetIndexHTML returns the index.html content
func GetIndexHTML() ([]byte, error) {
	return staticFS.ReadFile("dist/index.html")
}

// HasStaticFile checks if a static file exists
func HasStaticFile(path string) bool {
	_, err := staticFS.Open("dist" + path)
	return err == nil
}
