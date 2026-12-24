package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const projectConfig = "../../cmd/config/config.yaml"

func TestLoadProjectConfig(t *testing.T) {
	cfg, err := Load(projectConfig)
	if err != nil {
		t.Fatal(err)
	}

	provider := ProviderConfig{
		Cache:     CacheConfig{Size: 1000, TTL: 5 * time.Minute},
		RateLimit: RateLimitConfig{PerSecond: 10, Burst: 10},
		Retry:     RetryConfig{Attempts: 3, BaseDelay: 100 * time.Millisecond},
	}
	want := Config{
		Server: ServerConfig{
			Address: "localhost:8080", ReadTimeout: 5 * time.Second,
			WriteTimeout: 10 * time.Second, ShutdownTimeout: 10 * time.Second,
		},
		Aggregation: AggregationConfig{ProviderTimeout: 2 * time.Second, Cache: CacheConfig{Size: 1000, TTL: 5 * time.Minute}},
		Providers: ProvidersConfig{
			GarudaIndonesia: provider,
			LionAir:         provider,
			BatikAir:        provider,
			AirAsia:         provider,
		},
		BestValue: BestValueConfig{Price: 0.6, Duration: 0.25, Stops: 0.15},
		Mock: MockConfig{
			GarudaIndonesia: MockProviderConfig{50 * time.Millisecond, 100 * time.Millisecond, 1},
			LionAir:         MockProviderConfig{100 * time.Millisecond, 200 * time.Millisecond, 1},
			BatikAir:        MockProviderConfig{200 * time.Millisecond, 400 * time.Millisecond, 1},
			AirAsia:         MockProviderConfig{50 * time.Millisecond, 150 * time.Millisecond, 0.9},
		},
	}
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	valid, err := os.ReadFile(projectConfig)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, old, new, wantErr string
	}{
		{"unknown key", "success_rate:", "succes_rate:", "succes_rate"},
		{"bad duration", "min_delay: 50ms", "min_delay: fast", "fast"},
		{"min above max", "min_delay: 200ms", "min_delay: 900ms", "mock.batik_air: delays"},
		{"zero cache size", "size: 1000", "size: 0", "aggregation: cache.size"},
		{"zero provider cache size", "      size: 1000", "      size: 0", "garuda_indonesia: cache.size"},
		{"missing ttl", "ttl: 5m", "", "aggregation: cache.ttl"},
		{"zero rate", "per_second: 10", "per_second: 0", "garuda_indonesia: rate_limit.per_second"},
		{"zero burst", "burst: 10", "burst: 0", "garuda_indonesia: rate_limit.burst"},
		{"success rate above 1", "success_rate: 0.9", "success_rate: 90", "mock.airasia: success_rate"},
		{"zero attempts", "attempts: 3", "attempts: 0", "garuda_indonesia: retry.attempts"},
		{"zero base delay", "base_delay: 100ms", "base_delay: 0s", "garuda_indonesia: retry.base_delay"},
		{"missing address", "address: localhost:8080", "", "server: address"},
		{"zero read timeout", "read_timeout: 5s", "read_timeout: 0s", "server: read_timeout"},
		{"zero write timeout", " write_timeout: 10s", " write_timeout: 0s", "server: write_timeout"},
		{"zero shutdown timeout", "shutdown_timeout: 10s", "shutdown_timeout: 0s", "server: shutdown_timeout"},
		{"missing timeout", "provider_timeout: 2s", "", "aggregation: provider_timeout"},
		{"weights above 1", "price_weight: 0.6", "price_weight: 0.7", "best_value: weights must add up"},
		{"negative weight", "stops_weight: 0.15", "stops_weight: -0.15", "best_value: weights must not be negative"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			content := strings.Replace(string(valid), tt.old, tt.new, 1)
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("got %v, want ErrNotExist", err)
	}
}
