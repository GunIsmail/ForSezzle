// Command server starts the calculator HTTP API.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/GunIsmail/ForSezzle/backend/internal/calculator"
	"github.com/GunIsmail/ForSezzle/backend/internal/config"
	"github.com/GunIsmail/ForSezzle/backend/internal/httpapi"
)

func main() {
	settings, warnings := config.Load()

	// A bad setting does not stop the service, it falls back to a default. The
	// operator still has to be able to see that it happened.
	for i := 0; i < len(warnings); i++ {
		log.Printf("configuration warning: %s", warnings[i])
	}

	registry, err := calculator.Default()
	if err != nil {
		// The registry is built from constant data, so a failure here means the
		// program itself is wrong and it should not start at all.
		log.Fatalf("could not build the calculator registry: %v", err)
	}

	router := httpapi.NewRouter(httpapi.Options{
		Calculator:      registry,
		Version:         settings.Version,
		AllowedOrigins:  settings.AllowedOrigins,
		MaxRequestBytes: settings.MaxRequestBytes,
	})

	server := &http.Server{
		Addr:    settings.Addr(),
		Handler: router,
		// Without timeouts a slow or stuck client can hold a connection open
		// forever. Every value comes from the config package.
		ReadHeaderTimeout: settings.ReadHeaderTimeout,
		ReadTimeout:       settings.ReadTimeout,
		WriteTimeout:      settings.WriteTimeout,
		IdleTimeout:       settings.IdleTimeout,
	}

	// stopSignal is cancelled on Ctrl+C, or on the SIGTERM that Docker sends
	// when it stops the container.
	stopSignal, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		log.Printf("calculator API version %s listening on %s", settings.Version, server.Addr)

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
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), settings.ShutdownTimeout)
	defer cancelShutdown()

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		log.Printf("could not shut down cleanly: %v", err)
	}
}
