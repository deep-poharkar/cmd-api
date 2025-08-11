package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"obmondo-api/handlers"
)

const (
	DefaultPort = "8080"
	DefaultHost = "localhost"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = DefaultPort
	}

	// create HTTP server
	server := setupServer(port)

	// start server in a goroutine
	go func() {
		log.Printf("Server starting on http://%s:%s", DefaultHost, port)
		log.Printf("API endpoint: POST http://%s:%s/api/cmd", DefaultHost, port)
		log.Println("Usage examples:")
		log.Println("curl -X POST \"http://localhost:8080/api/cmd?command=ls\"")
		log.Println("curl -X POST -H \"Content-Type: application/json\" -d '{\"command\":\"pwd\"}' http://localhost:8080/api/cmd")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server failed to start: %v", err)
		}
	}()

	// interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Server shutting down gracefully...")

	// give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server exited successfully")
}

// setupServer configures the HTTP server with routes and middleware
func setupServer(port string) *http.Server {
	// Create a new HTTP mux (router)
	mux := http.NewServeMux()

	// Register our API endpoint
	mux.HandleFunc("/api/cmd", handlers.CommandHandler)

	// health check endpoint 
	mux.HandleFunc("/health", healthCheckHandler)

	// basic logging middleware
	handler := loggingMiddleware(mux)

	// Create and configure server
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server
}

//  provides a simple health check endpoint
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, `{"status":"error","message":"Method not allowed"}`)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","service":"cmd-api","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
}

// loggingMiddleware logs all incoming requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a custom response writer to capture status code
		wrapper := &responseWrapper{ResponseWriter: w, statusCode: http.StatusOK}

		// Call the next handler
		next.ServeHTTP(wrapper, r)

		// Log the request
		duration := time.Since(start)
		log.Printf("📝 %s %s %d %v %s",
			r.Method,
			r.URL.Path,
			wrapper.statusCode,
			duration,
			r.RemoteAddr,
		)
	})
}

// responseWrapper wraps http.ResponseWriter to capture status code
type responseWrapper struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWrapper) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
