package web

import (
	"embed"
	"io/fs"
)

//go:embed app.css fonts house.css img index.html js voice
var raw embed.FS

var Files fs.FS = stampedFS{raw}
