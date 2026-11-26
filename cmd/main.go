package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ShivpujanKr-NITJsr/internal/config"
	"github.com/ShivpujanKr-NITJsr/internal/database"
	_ "github.com/ShivpujanKr-NITJsr/internal/database/mysql"
	"github.com/ShivpujanKr-NITJsr/internal/handler"
	"github.com/ShivpujanKr-NITJsr/internal/router"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.ConfigLoad()

	if cfg.Mode != "" {
		gin.SetMode(cfg.Mode)
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close database connection: %v", err)
		}
	}()

	catHandler := handler.NewCatHandler(db)
	handlers := &router.Handlers{
		CatHandler: catHandler,
	}

	appRouter := router.SetUpRouter(handlers)
	server := &http.Server{
		Addr:    cfg.Port,
		Handler: appRouter,
	}

	log.Printf("Server running on port %s", cfg.Port)

	serverErr := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		if err != nil {
			return fmt.Errorf("start HTTP server: %w", err)
		}
		return nil
	case <-signalCtx.Done():
		log.Println("Shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		closeErr := server.Close()
		if closeErr != nil {
			return errors.Join(
				fmt.Errorf("gracefully shut down HTTP server: %w", err),
				fmt.Errorf("force close HTTP server: %w", closeErr),
			)
		}
		return fmt.Errorf("gracefully shut down HTTP server: %w", err)
	}
	if err := <-serverErr; err != nil {
		return fmt.Errorf("stop HTTP server: %w", err)
	}

	log.Println("HTTP server stopped")
	return nil
}
