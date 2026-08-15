package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"process_request/config"
	"process_request/handlers"
	"process_request/worker"
)

func main() {
	// Load Configuration from .env
	config.LoadConfig()

	// Initialize Database connection
	config.InitDB()
	if config.DB != nil {
		defer config.DB.Close()
	}

	// Initialize Worker Pool
	maxWorkers := config.AppConfig.WorkerPoolSize
	maxQueueSize := config.AppConfig.QueueMaxSize
	dispatcher := worker.NewDispatcher(maxWorkers, maxQueueSize)
	dispatcher.Run()
	defer dispatcher.Stop()

	// Initialize Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// Create request handler
	reqHandler := handlers.NewRequestHandler(dispatcher)

	// Routes
	e.POST("/process", reqHandler.HandleProcessRequest)

	// Start server in a separate goroutine
	go func() {
		if err := e.Start(":" + config.AppConfig.ServerPort); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server")
		}
	}()

	// Graceful Shutdown implementation
	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 10 seconds.
	// Use a buffered channel to avoid missing signals as recommended for signal.Notify
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Gracefully shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}

	log.Println("Server exited properly")
}
