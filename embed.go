package bb

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var distFS embed.FS

//go:embed docs/api/openapi.yaml
var openAPISpec []byte

func GetWebFS() (fs.FS, error) {
	return fs.Sub(distFS, "web/dist")
}

func GetOpenAPISpec() []byte {
	return openAPISpec
}
