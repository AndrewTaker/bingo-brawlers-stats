package bb

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var distFS embed.FS

func GetWebFS() (fs.FS, error) {
	return fs.Sub(distFS, "web/dist")
}
