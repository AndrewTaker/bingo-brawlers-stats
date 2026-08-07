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
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	logger := newLogger()
	slog.SetDefault(logger)

	dbPath := os.Getenv("BB_DB_PATH")
	if dbPath == "" {
		dbPath = "./bb.sqlite3"
	}

	if v := os.Getenv("BB_WIPE_DB"); v == "true" || v == "1" {
		for _, path := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
			_ = os.Remove(path)
		}
		slog.Info("database files removed", "db_path", dbPath)
	}

	store, err := store.NewStore(dbPath)
	if err != nil {
		slog.Error("failed to open store", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	service := service.NewService(store)

	secret := os.Getenv("BB_PASETO_SECRET")
	if secret == "" {
		buf := make([]byte, 32)
		_, _ = rand.Read(buf)
		secret = hex.EncodeToString(buf)
		slog.Warn("BB_PASETO_SECRET not set, using a random key; tokens will be invalidated on restart")
	}

	ttlHours := 24
	if v := os.Getenv("BB_TOKEN_TTL_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ttlHours = n
		}
	}

	bindAddr := os.Getenv("BB_BIND_ADDR")
	if bindAddr == "" {
		bindAddr = "127.0.0.1"
	}

	authManager := auth.NewManager(secret, time.Duration(ttlHours)*time.Hour)
	handler := api.NewHandler(service, authManager)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := service.BootstrapSuperuser(ctx, os.Getenv("BB_SUPERUSER_USERNAME"), os.Getenv("BB_SUPERUSER_PASSWORD")); err != nil {
		slog.Warn("failed to bootstrap superuser", "error", err)
	}

	e := echo.New()
	e.Logger = logger
	e.IPExtractor = echo.ExtractIPFromXFFHeader(echo.TrustLoopback(true))
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(c *echo.Context, id string) {
			c.SetLogger(c.Logger().With(slog.String("request_id", id)))
		},
	}))
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogLatency:       true,
		LogRemoteIP:      true,
		LogHost:          true,
		LogMethod:        true,
		LogURI:           true,
		LogUserAgent:     true,
		LogStatus:        true,
		LogContentLength: true,
		LogResponseSize:  true,
		HandleError:      true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			logger := c.Logger()
			if v.Error == nil {
				logger.LogAttrs(context.Background(), slog.LevelInfo, "REQUEST",
					slog.String("method", v.Method),
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.Duration("latency", v.Latency),
					slog.String("host", v.Host),
					slog.String("bytes_in", v.ContentLength),
					slog.Int64("bytes_out", v.ResponseSize),
					slog.String("user_agent", v.UserAgent),
					slog.String("remote_ip", v.RemoteIP),
				)
				return nil
			}

			logger.LogAttrs(context.Background(), slog.LevelError, "REQUEST_ERROR",
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("host", v.Host),
				slog.String("bytes_in", v.ContentLength),
				slog.Int64("bytes_out", v.ResponseSize),
				slog.String("user_agent", v.UserAgent),
				slog.String("remote_ip", v.RemoteIP),
				slog.String("error", v.Error.Error()),
			)
			return nil
		},
	}))
	e.Use(middleware.Recover())
	e.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "SAMEORIGIN",
		HSTSMaxAge:            31536000,
		HSTSExcludeSubdomains: true,
		ReferrerPolicy:        "strict-origin-when-cross-origin",
		ContentSecurityPolicy: "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'",
	}))
	e.Use(middleware.BodyLimit(1 << 20))
	e.Use(handler.AuthMiddleware)

	loginLimiter := middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
		Rate:      1,
		Burst:     5,
		ExpiresIn: 3 * time.Minute,
	})

	e.POST("/api/v1/auth/login", handler.Login, middleware.RateLimiter(loginLimiter))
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

	e.GET("/api/v1/spec", serveOpenAPISpec)
	e.GET("/docs", serveSwaggerUI)

	webFS, err := bb.GetWebFS()
	if err != nil {
		slog.Error("failed to initialize web fs", "error", err)
		os.Exit(1)
	}

	e.GET("/*", spaHandler(webFS))

	port := os.Getenv("BB_PORT")
	if n, err := strconv.Atoi(port); err != nil || n <= 0 || n > 65535 {
		port = "1323"
	}

	slog.Info("server started", "addr", bindAddr, "port", port, "db_path", dbPath)

	serveCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := (echo.StartConfig{
		Address:    net.JoinHostPort(bindAddr, port),
		HideBanner: true,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = 5 * time.Second
			s.ReadTimeout = 10 * time.Second
			s.WriteTimeout = 60 * time.Second
			s.IdleTimeout = 60 * time.Second
			return nil
		},
	}).Start(serveCtx, e); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

func newLogger() *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToLower(os.Getenv("BB_LOG_LEVEL")) {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}

func serveOpenAPISpec(c *echo.Context) error {
	c.Response().Header().Set("Content-Type", "application/yaml")
	return c.Blob(http.StatusOK, "application/yaml", bb.GetOpenAPISpec())
}

func serveSwaggerUI(c *echo.Context) error {
	const page = `<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Bingo Brawlers API — Docs</title>
	<link rel="stylesheet" href="/swagger/swagger-ui.css" />
</head>
<body>
	<div id="swagger-ui"></div>
	<script src="/swagger/swagger-ui-bundle.js"></script>
	<script src="/swagger/swagger-init.js"></script>
</body>
</html>`
	return c.HTML(http.StatusOK, page)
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
