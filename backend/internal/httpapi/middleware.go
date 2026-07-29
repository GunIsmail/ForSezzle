package httpapi

import (
	"log"
	"net/http"
	"time"
)

// statusRecorder remembers the status code so the logging middleware can print
// it. http.ResponseWriter does not expose the status once it is written.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rec *statusRecorder) WriteHeader(status int) {
	rec.status = status
	rec.ResponseWriter.WriteHeader(status)
}

// allowCORS lets the browser call this API from the frontend, which runs on a
// different port during development and is therefore a different origin.
//
// A single "*" in allowedOrigins allows any origin. Listing the origins is
// safer and is what the Docker setup does.
func allowCORS(next http.Handler, allowedOrigins []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && isOriginAllowed(origin, allowedOrigins) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			// Tell caches that the answer depends on the Origin header.
			w.Header().Add("Vary", "Origin")
		}

		// A preflight request only asks whether the real request is allowed, so
		// it is answered here and never reaches a handler.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isOriginAllowed(origin string, allowedOrigins []string) bool {
	for i := 0; i < len(allowedOrigins); i++ {
		if allowedOrigins[i] == "*" || allowedOrigins[i] == origin {
			return true
		}
	}
	return false
}

// logRequests writes one line per request with its method, path, status and
// duration.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 200 is the status net/http uses when a handler never calls
		// WriteHeader, so it is the right default here.
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, recorder.status, time.Since(start))
	})
}

// recoverPanic keeps one broken request from taking the whole server down.
//
// Without it a panic in a handler kills the process, so every other client
// loses its connection as well.
func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			problem := recover()
			if problem != nil {
				log.Printf("panic while handling %s %s: %v", r.Method, r.URL.Path, problem)
				writeError(w, http.StatusInternalServerError, apiError{
					Code:    codeInternalError,
					Message: "an unexpected error occurred",
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}
