package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func withWebUI(api http.Handler, root string) http.Handler {
	if root == "" {
		return api
	}
	files := http.FileServer(http.Dir(root))
	index := filepath.Join(root, "index.html")
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		path := request.URL.Path
		if path == "/healthz" || path == "/api" || strings.HasPrefix(path, "/api/") || (request.Method != http.MethodGet && request.Method != http.MethodHead) {
			api.ServeHTTP(writer, request)
			return
		}
		name := filepath.Join(root, filepath.Clean("/"+path))
		if info, err := os.Stat(name); err == nil && info.Mode().IsRegular() {
			files.ServeHTTP(writer, request)
			return
		}
		if filepath.Ext(path) != "" {
			http.NotFound(writer, request)
			return
		}
		http.ServeFile(writer, request, index)
	})
}
