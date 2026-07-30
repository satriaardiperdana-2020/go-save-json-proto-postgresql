package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/config"
	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/handler"
	"github.com/satriaardiperdana-2020/go-save-json-proto-postgresql/internal/store"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load("config-development.yaml")
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// 2. Connect to database
	pool, err := pgxpool.New(context.Background(), cfg.Database.URL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	// 3. Initialize store and handler
	st := store.NewStore(pool)
	productHandler := &handler.ProductHandler{Store: st}

	// 4. Setup Echo server
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))

	// 5. Register routes
	e.POST("/api/v1/products", productHandler.CreateProduct)

	// 6. Start server
	go func() {
		port := cfg.Server.Port
		if port == "" {
			port = "8080"
		}
		if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed:", err)
		}
	}()

	// 7. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("Shutdown error:", err)
	}
}
