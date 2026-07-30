package main

import (
	"html/template"
	"io"
	"log"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type TemplateRenderer struct {
	templates *template.Template
}

func (t *TemplateRenderer) Render(c *echo.Context, w io.Writer, name string, data any) error {
	if viewContext, isMap := data.(map[string]any); isMap {
		viewContext["reverse"] = c.RouteInfo().Reverse
	}

	return t.templates.ExecuteTemplate(w, name, data)
}

func main() {
	_ = os.Remove("./bb.sqlite3")

	store, err := NewStore("./bb.sqlite3")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	handler := NewHandler(store)

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Renderer = &TemplateRenderer{
		templates: template.Must(template.ParseGlob("templates/*.html")),
	}

	e.GET("/api/v1/players", handler.GetAllPlayers)
	e.GET("/api/v1/squares", handler.GetAllSquares)
	e.GET("/api/v1/matches", handler.GetAllMatches)
	e.GET("/match/create", handler.CreateMatchWebGet)
	e.POST("/match/create", handler.CreateMatchWebPost)

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
