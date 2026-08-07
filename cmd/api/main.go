package main

import (
	"bb"
	"bb/internal/auth"
	api "bb/internal/handler"
	"bb/internal/service"
	"bb/internal/store"
	"context"
	"crypto/rand"
	"encoding/hex"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	for _, path := range []string{"./bb.sqlite3", "./bb.sqlite3-wal", "./bb.sqlite3-shm"} {
		_ = os.Remove(path)
	}

	store, err := store.NewStore("./bb.sqlite3")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	service := service.NewService(store)

	secret := os.Getenv("BB_PASETO_SECRET")
	if secret == "" {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		secret = hex.EncodeToString(buf)
		log.Println("WARNING: BB_PASETO_SECRET not set, using a random key; tokens will be invalidated on restart")
	}

	ttlHours := 24
	if v := os.Getenv("BB_TOKEN_TTL_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ttlHours = n
		}
	}

	authManager := auth.NewManager(secret, time.Duration(ttlHours)*time.Hour)
	handler := api.NewHandler(service, authManager)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := service.BootstrapSuperuser(ctx, os.Getenv("BB_SUPERUSER_USERNAME"), os.Getenv("BB_SUPERUSER_PASSWORD")); err != nil {
		log.Printf("WARNING: failed to bootstrap superuser: %v", err)
	}

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(handler.AuthMiddleware)

	e.POST("/api/v1/auth/login", handler.Login)
	e.POST("/api/v1/users", handler.CreateUser)
	e.GET("/api/v1/users", handler.GetAllUsers)
	e.GET("/api/v1/users/me", handler.GetMe)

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

	e.GET("/api/v1/squares", handler.GetAllSquares)
	e.POST("/api/v1/squares", handler.CreateSquare)
	e.GET("/api/v1/squares/:id", handler.GetSquare)
	e.PATCH("/api/v1/squares/:id", handler.UpdateSquare)
	e.DELETE("/api/v1/squares/:id", handler.DeleteSquare)

	e.GET("/api/v1/matches", handler.GetAllMatches)
	e.POST("/api/v1/matches", handler.CreateMatch)
	e.GET("/api/v1/matches/:id", handler.GetMatch)
	e.PATCH("/api/v1/matches/:id", handler.UpdateMatch)
	e.DELETE("/api/v1/matches/:id", handler.DeleteMatch)

	e.GET("/api/v1/scores", handler.GetAllScores)
	e.POST("/api/v1/scores", handler.CreateScore)
	e.GET("/api/v1/scores/:id", handler.GetScore)
	e.PATCH("/api/v1/scores/:id", handler.UpdateScore)
	e.DELETE("/api/v1/scores/:id", handler.DeleteScore)

	e.GET("/api/v1/stats/overview", handler.GetOverviewStats)
	e.GET("/api/v1/stats/leaderboard", handler.GetLeaderboardStats)
	e.GET("/api/v1/stats/players/:id", handler.GetPlayerStats)
	e.GET("/api/v1/stats/head2head", handler.GetHeadToHeadStats)
	e.GET("/api/v1/stats/favorite-square", handler.GetFavoriteSquareStats)
	e.GET("/api/v1/stats/seasons", handler.GetSeasonStats)
	e.GET("/api/v1/stats/squares", handler.GetSquareStats)

	webFS, err := bb.GetWebFS()
	if err != nil {
		log.Fatalf("failed to initialize web fs: %v", err)
	}

	e.GET("/*", spaHandler(webFS))

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

func spaHandler(staticFS fs.FS) echo.HandlerFunc {
	fileServer := http.FileServer(http.FS(staticFS))

	return func(c *echo.Context) error {
		reqPath := filepath.Clean(c.Request().URL.Path)
		reqPath = strings.TrimPrefix(reqPath, "/")

		if strings.HasPrefix(reqPath, "api/") {
			return echo.ErrNotFound
		}

		if reqPath != "" {
			f, err := staticFS.Open(reqPath)
			if err == nil {
				stat, err := f.Stat()
				_ = f.Close()

				if err == nil && !stat.IsDir() {
					fileServer.ServeHTTP(c.Response(), c.Request())
					return nil
				}
			}
		}

		indexBytes, err := fs.ReadFile(staticFS, "index.html")
		if err != nil {
			return echo.NewHTTPError(http.StatusNotFound, "index.html not found")
		}

		return c.HTML(http.StatusOK, string(indexBytes))
	}
}
