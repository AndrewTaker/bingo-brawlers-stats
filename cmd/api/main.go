package main

import (
	api "bb/internal/handler"
	"bb/internal/service"
	"bb/internal/store"
	"log"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	_ = os.Remove("./bb.sqlite3")

	store, err := store.NewStore("./bb.sqlite3")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	service := service.NewService(store)
	handler := api.NewHandler(service)

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/api/v1/players/:id", handler.GetPlayer)
	e.PATCH("/api/v1/players/:id", handler.UpdatePlayer)
	e.DELETE("/api/v1/players/:id", handler.DeletePlayer)
	e.POST("/api/v1/players", handler.CreatePlayer)
	e.GET("/api/v1/players", handler.GetAllPlayers)

	e.GET("/api/v1/seasons/:id", handler.GetSeason)
	e.PATCH("/api/v1/seasons/:id", handler.UpdateSeason)
	e.DELETE("/api/v1/seasons/:id", handler.DeleteSeason)
	e.POST("/api/v1/seasons", handler.CreateSeason)
	e.GET("/api/v1/seasons", handler.GetAllSeasons)

	// e.POST("/api/v1/match", handler.CreateMatch)
	// e.GET("/api/v1/players", handler.GetAllPlayers)
	// e.GET("/api/v1/squares", handler.GetAllSquares)
	// e.GET("/api/v1/matches", handler.GetAllMatches)
	// e.GET("/match/create", handler.CreateMatchWebGet)
	// e.POST("/match/create", handler.CreateMatchWebPost)

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
