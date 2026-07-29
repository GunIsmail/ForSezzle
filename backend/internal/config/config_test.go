package config

import (
	"strings"
	"testing"
	"time"
)

// clearEnvironment unsets every variable Load reads, so a test starts from a
// known state no matter what the machine has set.
func clearEnvironment(t *testing.T) {
	t.Helper()

	names := []string{
		"PORT", "APP_VERSION", "ALLOWED_ORIGINS",
		"READ_HEADER_TIMEOUT", "READ_TIMEOUT", "WRITE_TIMEOUT", "IDLE_TIMEOUT",
		"SHUTDOWN_TIMEOUT", "MAX_REQUEST_BYTES",
	}
	for i := 0; i < len(names); i++ {
		t.Setenv(names[i], "")
	}
}

func TestLoadUsesDefaultsWhenNothingIsSet(t *testing.T) {
	clearEnvironment(t)

	config, warnings := Load()

	if config.Port != DefaultPort {
		t.Errorf("Port = %q, want %q", config.Port, DefaultPort)
	}
	if config.Version != DefaultVersion {
		t.Errorf("Version = %q, want %q", config.Version, DefaultVersion)
	}
	if config.ReadTimeout != DefaultReadTimeout {
		t.Errorf("ReadTimeout = %s, want %s", config.ReadTimeout, DefaultReadTimeout)
	}
	if config.MaxRequestBytes != DefaultMaxRequestBytes {
		t.Errorf("MaxRequestBytes = %d, want %d", config.MaxRequestBytes, DefaultMaxRequestBytes)
	}
	if config.Addr() != ":"+DefaultPort {
		t.Errorf("Addr() = %q, want %q", config.Addr(), ":"+DefaultPort)
	}

	// The default origin list is "*", which is exactly the case that has to
	// produce a warning.
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want one warning about the open origin list", warnings)
	}
	if warnings[0].Setting != "ALLOWED_ORIGINS" {
		t.Errorf("warning is about %q, want ALLOWED_ORIGINS", warnings[0].Setting)
	}
}

func TestLoadReadsValidValues(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("PORT", "9000")
	t.Setenv("APP_VERSION", "1.2.3")
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:5173, http://calculator.test")
	t.Setenv("READ_TIMEOUT", "30s")
	t.Setenv("SHUTDOWN_TIMEOUT", "2m")
	t.Setenv("MAX_REQUEST_BYTES", "8192")

	config, warnings := Load()

	if config.Port != "9000" {
		t.Errorf("Port = %q, want 9000", config.Port)
	}
	if config.Version != "1.2.3" {
		t.Errorf("Version = %q, want 1.2.3", config.Version)
	}
	if config.ReadTimeout != 30*time.Second {
		t.Errorf("ReadTimeout = %s, want 30s", config.ReadTimeout)
	}
	if config.ShutdownTimeout != 2*time.Minute {
		t.Errorf("ShutdownTimeout = %s, want 2m", config.ShutdownTimeout)
	}
	if config.MaxRequestBytes != 8192 {
		t.Errorf("MaxRequestBytes = %d, want 8192", config.MaxRequestBytes)
	}

	wantOrigins := []string{"http://localhost:5173", "http://calculator.test"}
	if len(config.AllowedOrigins) != len(wantOrigins) {
		t.Fatalf("AllowedOrigins = %v, want %v", config.AllowedOrigins, wantOrigins)
	}
	for i := 0; i < len(wantOrigins); i++ {
		if config.AllowedOrigins[i] != wantOrigins[i] {
			t.Errorf("AllowedOrigins[%d] = %q, want %q", i, config.AllowedOrigins[i], wantOrigins[i])
		}
	}

	// Named origins are the safe case, so there is nothing to warn about.
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestLoadWarnsAndFallsBackOnUnusableValues(t *testing.T) {
	tests := []struct {
		name     string
		variable string
		value    string
	}{
		{"port that is not a number", "PORT", "http"},
		{"port above the valid range", "PORT", "70000"},
		{"port below the valid range", "PORT", "0"},
		{"negative port", "PORT", "-1"},
		{"timeout without a unit", "READ_TIMEOUT", "30"},
		{"timeout that is not a duration", "WRITE_TIMEOUT", "soon"},
		{"zero timeout", "IDLE_TIMEOUT", "0s"},
		{"negative timeout", "SHUTDOWN_TIMEOUT", "-5s"},
		{"body limit that is not a number", "MAX_REQUEST_BYTES", "plenty"},
		{"body limit that is too small", "MAX_REQUEST_BYTES", "8"},
		{"body limit that is too large", "MAX_REQUEST_BYTES", "999999999"},
	}

	for i := 0; i < len(tests); i++ {
		test := tests[i]
		t.Run(test.name, func(t *testing.T) {
			clearEnvironment(t)
			// Naming the origins keeps the open origin warning out of the way,
			// so only the warning under test is left.
			t.Setenv("ALLOWED_ORIGINS", "http://localhost:5173")
			t.Setenv(test.variable, test.value)

			config, warnings := Load()

			if len(warnings) != 1 {
				t.Fatalf("warnings = %v, want exactly one about %s", warnings, test.variable)
			}
			if warnings[0].Setting != test.variable {
				t.Errorf("warning is about %q, want %q", warnings[0].Setting, test.variable)
			}
			if !strings.Contains(warnings[0].String(), test.variable) {
				t.Errorf("warning text %q does not name the setting", warnings[0].String())
			}

			// The service still has a usable configuration.
			assertDefaults(t, config, test.variable)
		})
	}
}

// assertDefaults checks that the setting under test fell back to its default.
func assertDefaults(t *testing.T, config Config, variable string) {
	t.Helper()

	switch variable {
	case "PORT":
		if config.Port != DefaultPort {
			t.Errorf("Port = %q, want the default %q", config.Port, DefaultPort)
		}
	case "READ_TIMEOUT":
		if config.ReadTimeout != DefaultReadTimeout {
			t.Errorf("ReadTimeout = %s, want the default %s", config.ReadTimeout, DefaultReadTimeout)
		}
	case "WRITE_TIMEOUT":
		if config.WriteTimeout != DefaultWriteTimeout {
			t.Errorf("WriteTimeout = %s, want the default %s", config.WriteTimeout, DefaultWriteTimeout)
		}
	case "IDLE_TIMEOUT":
		if config.IdleTimeout != DefaultIdleTimeout {
			t.Errorf("IdleTimeout = %s, want the default %s", config.IdleTimeout, DefaultIdleTimeout)
		}
	case "SHUTDOWN_TIMEOUT":
		if config.ShutdownTimeout != DefaultShutdownTimeout {
			t.Errorf("ShutdownTimeout = %s, want the default %s", config.ShutdownTimeout, DefaultShutdownTimeout)
		}
	case "MAX_REQUEST_BYTES":
		if config.MaxRequestBytes != DefaultMaxRequestBytes {
			t.Errorf("MaxRequestBytes = %d, want the default %d", config.MaxRequestBytes, DefaultMaxRequestBytes)
		}
	}
}

func TestLoadTrimsAndFallsBackOnAnEmptyOriginList(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("ALLOWED_ORIGINS", " , , ")

	config, warnings := Load()

	// A list of separators only leaves nothing usable, so the default applies.
	if len(config.AllowedOrigins) != 1 || config.AllowedOrigins[0] != DefaultAllowedOrigins {
		t.Errorf("AllowedOrigins = %v, want the default %q", config.AllowedOrigins, DefaultAllowedOrigins)
	}
	if len(warnings) == 0 {
		t.Error("warnings = none, want one about the unusable origin list")
	}
}

func TestLoadIgnoresSurroundingSpaces(t *testing.T) {
	clearEnvironment(t)
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:5173")
	t.Setenv("PORT", "  9001  ")
	t.Setenv("READ_TIMEOUT", "  15s  ")

	config, warnings := Load()

	if config.Port != "9001" {
		t.Errorf("Port = %q, want 9001", config.Port)
	}
	if config.ReadTimeout != 15*time.Second {
		t.Errorf("ReadTimeout = %s, want 15s", config.ReadTimeout)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}
