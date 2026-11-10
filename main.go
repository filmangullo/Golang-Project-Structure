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
	"your_project_name/config"
	"your_project_name/initializers"
)

const (
	shutdownTimeout = 15 * time.Second
	readTimeout     = 15 * time.Second
	writeTimeout    = 30 * time.Second
	idleTimeout     = 60 * time.Second
)

func main() {
	if err := run(); err != nil {
		log.Printf("[FATAL] Application terminated: %v", err)
		os.Exit(1)
	}
}

func run() error {
	// --------------------------------------------------
	// Initialize Application
	// --------------------------------------------------

	initializers.Root()

	appConfig, err := config.App()
	if err != nil {
		return fmt.Errorf("load application configuration: %w", err)
	}

	// --------------------------------------------------
	// Initialize Router
	// --------------------------------------------------

	router := initializers.Api()

	// --------------------------------------------------
	// Configure HTTP Server
	// --------------------------------------------------

	server := &http.Server{
		Addr:         ":" + appConfig.AppPort,
		Handler:      router,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	// --------------------------------------------------
	// Start HTTP Server
	// --------------------------------------------------

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf(
			"[INFO] %s is running on port %s (%s)",
			appConfig.AppName,
			appConfig.AppPort,
			appConfig.AppEnv,
		)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// --------------------------------------------------
	// Wait for Shutdown Signal
	// --------------------------------------------------

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	select {
	case sig := <-quit:
		log.Printf("[INFO] Received shutdown signal: %s", sig)

	case err := <-serverErrors:
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	// --------------------------------------------------
	// Graceful Shutdown
	// --------------------------------------------------

	ctx, cancel := context.WithTimeout(
		context.Background(),
		shutdownTimeout,
	)
	defer cancel()

	log.Println("[INFO] Shutting down HTTP server...")

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("[WARN] Graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("[ERROR] Force close failed: %v", closeErr)
		}
	}

	log.Println("[INFO] Application shutdown completed.")

	return nil
}
