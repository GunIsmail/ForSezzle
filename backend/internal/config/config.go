// Package config reads every setting the service needs at startup.
//
// It is the only place that touches the environment. Nothing else in the
// codebase reads an environment variable or hardcodes a limit, so all the
// values that could differ between a laptop and a container are listed here
// in one file.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Default values, used when a variable is unset or unusable.
const (
	DefaultPort              = "8080"
	DefaultVersion           = "dev"
	DefaultAllowedOrigins    = "*"
	DefaultReadHeaderTimeout = 5 * time.Second
	DefaultReadTimeout       = 10 * time.Second
	DefaultWriteTimeout      = 10 * time.Second
	DefaultIdleTimeout       = 60 * time.Second
	DefaultShutdownTimeout   = 10 * time.Second
	DefaultMaxRequestBytes   = 4096
)

// Bounds that a value has to stay inside to be accepted.
const (
	minPort            = 1
	maxPort            = 65535
	minMaxRequestBytes = 64
	maxMaxRequestBytes = 1 << 20 // 1 MiB
)

// Config is the settings the service runs with.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port string
	// Version is reported by the health endpoint.
	Version string
	// AllowedOrigins lists the browser origins allowed to call the API.
	AllowedOrigins []string
	// ReadHeaderTimeout is how long a client may take to send its headers.
	ReadHeaderTimeout time.Duration
	// ReadTimeout is how long a client may take to send a whole request.
	ReadTimeout time.Duration
	// WriteTimeout is how long the server may take to send a response.
	WriteTimeout time.Duration
	// IdleTimeout is how long a kept alive connection may sit unused.
	IdleTimeout time.Duration
	// ShutdownTimeout is how long running requests get to finish after a stop
	// signal arrives.
	ShutdownTimeout time.Duration
	// MaxRequestBytes is the largest request body the API will read.
	MaxRequestBytes int64
}

// Addr is the address to pass to http.Server.
func (c Config) Addr() string {
	return ":" + c.Port
}

// Warning is a configuration problem that did not stop the service.
//
// A bad value is replaced with the default rather than refusing to start,
// because a calculator that runs with a default timeout is more useful than one
// that will not boot. The operator still has to be told, which is what these
// are for.
type Warning struct {
	Setting string
	Message string
}

func (w Warning) String() string {
	return fmt.Sprintf("%s: %s", w.Setting, w.Message)
}

// Load reads the configuration and returns it together with any warnings.
func Load() (Config, []Warning) {
	reader := &envReader{}

	config := Config{
		Port:              reader.port("PORT", DefaultPort),
		Version:           reader.text("APP_VERSION", DefaultVersion),
		AllowedOrigins:    reader.origins("ALLOWED_ORIGINS", DefaultAllowedOrigins),
		ReadHeaderTimeout: reader.duration("READ_HEADER_TIMEOUT", DefaultReadHeaderTimeout),
		ReadTimeout:       reader.duration("READ_TIMEOUT", DefaultReadTimeout),
		WriteTimeout:      reader.duration("WRITE_TIMEOUT", DefaultWriteTimeout),
		IdleTimeout:       reader.duration("IDLE_TIMEOUT", DefaultIdleTimeout),
		ShutdownTimeout:   reader.duration("SHUTDOWN_TIMEOUT", DefaultShutdownTimeout),
		MaxRequestBytes:   reader.bytes("MAX_REQUEST_BYTES", DefaultMaxRequestBytes),
	}

	return config, reader.warnings
}

// envReader reads one variable at a time and collects the warnings, so each
// reader below does not have to pass a warning list around.
type envReader struct {
	warnings []Warning
}

func (r *envReader) warn(setting string, message string) {
	r.warnings = append(r.warnings, Warning{Setting: setting, Message: message})
}

// raw returns the trimmed value of a variable, or "" when it is not set.
func (r *envReader) raw(name string) string {
	return strings.TrimSpace(os.Getenv(name))
}

func (r *envReader) text(name string, fallback string) string {
	value := r.raw(name)
	if value == "" {
		return fallback
	}
	return value
}

func (r *envReader) port(name string, fallback string) string {
	value := r.raw(name)
	if value == "" {
		return fallback
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		r.warn(name, fmt.Sprintf("%q is not a number, using %s", value, fallback))
		return fallback
	}
	if number < minPort || number > maxPort {
		r.warn(name, fmt.Sprintf("%d is outside %d-%d, using %s", number, minPort, maxPort, fallback))
		return fallback
	}
	return value
}

func (r *envReader) duration(name string, fallback time.Duration) time.Duration {
	value := r.raw(name)
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		r.warn(name, fmt.Sprintf("%q is not a duration such as 10s or 1m, using %s", value, fallback))
		return fallback
	}
	if parsed <= 0 {
		r.warn(name, fmt.Sprintf("%s must be positive, using %s", value, fallback))
		return fallback
	}
	return parsed
}

func (r *envReader) bytes(name string, fallback int64) int64 {
	value := r.raw(name)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		r.warn(name, fmt.Sprintf("%q is not a number, using %d", value, fallback))
		return fallback
	}
	if parsed < minMaxRequestBytes || parsed > maxMaxRequestBytes {
		r.warn(name, fmt.Sprintf("%d is outside %d-%d bytes, using %d",
			parsed, minMaxRequestBytes, maxMaxRequestBytes, fallback))
		return fallback
	}
	return parsed
}

// origins turns "http://a.test, http://b.test" into a list.
func (r *envReader) origins(name string, fallback string) []string {
	value := r.raw(name)
	if value == "" {
		value = fallback
	}

	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))

	for i := 0; i < len(parts); i++ {
		origin := strings.TrimSpace(parts[i])
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	if len(origins) == 0 {
		r.warn(name, fmt.Sprintf("no usable origin found in %q, using %s", value, fallback))
		return []string{fallback}
	}

	// This is the default because it makes local development painless, but it
	// lets any website call the API, so a deployment should name its origins.
	for i := 0; i < len(origins); i++ {
		if origins[i] == "*" {
			r.warn(name, "every origin is allowed; set an explicit list of origins before deploying")
			break
		}
	}

	return origins
}
