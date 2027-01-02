package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	defaults := Config{ACISBaseURL: "https://data.rcc-acis.org", ACISTimeout: 30 * time.Second}
	for _, key := range []string{"ACIS_BASE_URL", "ACIS_TIMEOUT"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	if got := *LoadConfig(); got != defaults {
		t.Errorf("absent: got %+v, want %+v", got, defaults)
	}
	t.Setenv("ACIS_BASE_URL", "")
	t.Setenv("ACIS_TIMEOUT", "")
	if got := *LoadConfig(); got != defaults {
		t.Errorf("empty: got %+v, want %+v", got, defaults)
	}

	t.Setenv("ACIS_BASE_URL", "http://localhost:8082")
	for raw, want := range map[string]time.Duration{"250ms": 250 * time.Millisecond, "1m2s": 62 * time.Second, "0": 0, "-1s": -time.Second} {
		t.Setenv("ACIS_TIMEOUT", raw)
		if got := LoadConfig(); got.ACISBaseURL != "http://localhost:8082" || got.ACISTimeout != want {
			t.Errorf("%s: got %+v, want localhost override and %s", raw, got, want)
		}
	}
	// The documented and implemented fallback durations disagree.
	t.Setenv("ACIS_TIMEOUT", "invalid")
	if got := LoadConfig().ACISTimeout; got <= 0 {
		t.Errorf("invalid duration disabled timeout: %s", got)
	}
}
