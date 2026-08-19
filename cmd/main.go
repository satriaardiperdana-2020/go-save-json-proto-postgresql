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
	cfg, err := config.Load("config-development.yaml")
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.Database.URL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer pool.Close()

	st := store.NewStore(pool)
	productHandler := &handler.ProductHandler{Store: st}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))

	e.POST("/api/v1/products", productHandler.CreateProduct)
	e.GET("/api/v1/products/:id/summary", productHandler.GetProductSummary)

	go func() {
		port := cfg.Server.Port
		if port == "" {
			port = "8080"
		}
		if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("Shutdown error:", err)
	}
}
