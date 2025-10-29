package web

import (
	"embed"
	"net/http"

	"github.com/benbjohnson/hashfs"
)

//go:embed static/*
var staticFS embed.FS

var staticHashFS = hashfs.NewFS(staticFS)

func StaticPath(path string) string {
	return "/" + staticHashFS.HashName("static/"+path)
}

func StaticHandler() http.Handler {
	return hashfs.FileServer(staticHashFS)
}
