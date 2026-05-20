package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Ecommerce/internal/app"
	"Ecommerce/internal/shared/database"
)

func main() {
	log.Println("Initializing development server...")

	// 1. Establish connections to external infrastructure (Postgres Database via GORM)
	db := database.ConnectPostgres()
	_ = db // Keep reference to database connection pool for repository layers

	// 2. Instantiate an isolated, private URL multiplexer (Router)
	// We avoid http.DefaultServeMux to ensure code isolation and prevent security vulnerabilities.
	mux := http.NewServeMux()

	// 3. Register application routes on our multiplexer
	app.RegisterRoutes(mux)

	// 4. Define our custom HTTP server settings to avoid resource leaks (Slowloris attacks)
	server := &http.Server{
		Addr:         ":9000",           // Host port string (listens on all network adapters inside the container)
		Handler:      mux,               // Route multiplexer
		ReadTimeout:  5 * time.Second,   // Time allowed to read request headers/body
		WriteTimeout: 10 * time.Second,  // Max time allowed to write the response back to client
		IdleTimeout:  120 * time.Second, // Max time a keep-alive connection will stay open
	}

	// 5. Implement advanced GRACEFUL SHUTDOWN
	// Create a channel that listens for termination signals from the Operating System or Docker Compose (SIGINT, SIGTERM)
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// Spawning the server listener asynchronously in a background Goroutine
	go func() {
		log.Printf("Http server running in container on port :9000")
		// ListenAndServe launches the server. When running in container,
		// it returns http.ErrServerClosed once Shutdown() is triggered.
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server startup failed: %s\n", err)
		}
	}()

	// 6. Block the execution flow here until we receive a termination signal
	sig := <-shutdownChan
	log.Printf("Received termination signal [%s]. Shutting down server gracefully...\n", sig)

	// Create a context with a timeout. This tells the server: "You have 10 seconds
	// to wrap up any ongoing requests before we cut you off."
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Instruct the server to stop accepting new requests and drain current active connections.
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown aggressively: %s\n", err)
	}

	log.Println("Server gracefully stopped. Goodbye!")
}
