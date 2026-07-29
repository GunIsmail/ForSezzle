// Command server starts the calculator HTTP API.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
	"github.com/GunIsmail/ForSezzle/backend/internal/httpapi"
)

const (
	defaultPort           = "8080"
	defaultAllowedOrigins = "*"
	defaultVersion        = "dev"
	shutdownTimeout       = 10 * time.Second
)

func main() {
	registry, err := calculator.Default()
	if err != nil {
		// The registry is built from constant data, so a failure here means the
		// program itself is wrong and it should not start at all.
		log.Fatalf("could not build the calculator registry: %v", err)
	}

	port := envOrDefault("PORT", defaultPort)
	version := envOrDefault("APP_VERSION", defaultVersion)
	origins := splitOrigins(envOrDefault("ALLOWED_ORIGINS", defaultAllowedOrigins))

	server := &http.Server{
		Addr:    ":" + port,
		Handler: httpapi.NewRouter(registry, version, origins),
		// Without timeouts a slow or stuck client can hold a connection open
		// forever, so they are set explicitly.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// stopSignal is cancelled on Ctrl+C, or on the SIGTERM that Docker sends
	// when it stops the container.
	stopSignal, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		log.Printf("calculator API listening on %s", server.Addr)

		err := server.ListenAndServe()
		// ErrServerClosed is the normal result of Shutdown, not a failure.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	// Done() returns a channel that is closed when the signal arrives. Reading
	// from it blocks main until then.
	<-stopSignal.Done()
	log.Println("shutting down")

	// Shutdown waits for the requests that are already running to finish,
	// instead of cutting them off in the middle.
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		log.Printf("could not shut down cleanly: %v", err)
	}
}

// envOrDefault reads an environment variable and falls back when it is not set.
func envOrDefault(name string, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}

// splitOrigins turns "http://a.com, http://b.com" into a list of origins.
func splitOrigins(value string) []string {
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))

	for i := 0; i < len(parts); i++ {
		origin := strings.TrimSpace(parts[i])
		if origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}
