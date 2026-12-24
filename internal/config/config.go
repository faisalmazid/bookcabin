package config

import (
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Server      ServerConfig      `yaml:"server"`
	Aggregation AggregationConfig `yaml:"aggregation"`
	Providers   ProvidersConfig   `yaml:"providers"`
	BestValue   BestValueConfig   `yaml:"best_value"`
	Mock        MockConfig        `yaml:"mock"`
}

type ServerConfig struct {
	Address         string        `yaml:"address"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type AggregationConfig struct {
	ProviderTimeout time.Duration `yaml:"provider_timeout"`
	Cache           CacheConfig   `yaml:"cache"`
}

type BestValueConfig struct {
	Price    float64 `yaml:"price_weight"`
	Duration float64 `yaml:"duration_weight"`
	Stops    float64 `yaml:"stops_weight"`
}

type ProvidersConfig struct {
	GarudaIndonesia ProviderConfig `yaml:"garuda_indonesia"`
	LionAir         ProviderConfig `yaml:"lion_air"`
	BatikAir        ProviderConfig `yaml:"batik_air"`
	AirAsia         ProviderConfig `yaml:"airasia"`
}

type ProviderConfig struct {
	Cache     CacheConfig     `yaml:"cache"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Retry     RetryConfig     `yaml:"retry"`
}

type RetryConfig struct {
	Attempts  int           `yaml:"attempts"`
	BaseDelay time.Duration `yaml:"base_delay"`
}

type CacheConfig struct {
	Size int           `yaml:"size"`
	TTL  time.Duration `yaml:"ttl"`
}

type RateLimitConfig struct {
	PerSecond float64 `yaml:"per_second"`
	Burst     int     `yaml:"burst"`
}

type MockConfig struct {
	GarudaIndonesia MockProviderConfig `yaml:"garuda_indonesia"`
	LionAir         MockProviderConfig `yaml:"lion_air"`
	BatikAir        MockProviderConfig `yaml:"batik_air"`
	AirAsia         MockProviderConfig `yaml:"airasia"`
}

type MockProviderConfig struct {
	MinDelay    time.Duration `yaml:"min_delay"`
	MaxDelay    time.Duration `yaml:"max_delay"`
	SuccessRate float64       `yaml:"success_rate"`
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: %w", err)
	}
	defer file.Close()

	var cfg Config
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: decode %s: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("config: invalid %s: %w", path, err)
	}
	return cfg, nil
}

func (c Config) validate() error {
	p := c.Providers
	errs := []error{
		c.Server.validate(),
		c.Aggregation.Cache.validate("aggregation"),
		p.GarudaIndonesia.validate("garuda_indonesia"),
		p.LionAir.validate("lion_air"),
		p.BatikAir.validate("batik_air"),
		p.AirAsia.validate("airasia"),
		c.BestValue.validate(),
		c.Mock.GarudaIndonesia.validate("mock.garuda_indonesia"),
		c.Mock.LionAir.validate("mock.lion_air"),
		c.Mock.BatikAir.validate("mock.batik_air"),
		c.Mock.AirAsia.validate("mock.airasia"),
	}
	if c.Aggregation.ProviderTimeout <= 0 {
		errs = append(errs, errors.New("aggregation: provider_timeout must be positive"))
	}
	return errors.Join(errs...)
}

func (s ServerConfig) validate() error {
	var errs []error
	if s.Address == "" {
		errs = append(errs, errors.New("server: address must not be empty"))
	}
	if s.ReadTimeout <= 0 {
		errs = append(errs, errors.New("server: read_timeout must be positive"))
	}
	if s.WriteTimeout <= 0 {
		errs = append(errs, errors.New("server: write_timeout must be positive"))
	}
	if s.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("server: shutdown_timeout must be positive"))
	}
	return errors.Join(errs...)
}

func (b BestValueConfig) validate() error {
	if b.Price < 0 || b.Duration < 0 || b.Stops < 0 {
		return errors.New("best_value: weights must not be negative")
	}
	if sum := b.Price + b.Duration + b.Stops; math.Abs(sum-1) > 1e-9 {
		return fmt.Errorf("best_value: weights must add up to 1, got %g", sum)
	}
	return nil
}

func (p ProviderConfig) validate(name string) error {
	errs := []error{p.Cache.validate(name)}
	if p.RateLimit.PerSecond <= 0 {
		errs = append(errs, fmt.Errorf("%s: rate_limit.per_second must be positive", name))
	}
	if p.RateLimit.Burst <= 0 {
		errs = append(errs, fmt.Errorf("%s: rate_limit.burst must be positive", name))
	}
	if p.Retry.Attempts <= 0 {
		errs = append(errs, fmt.Errorf("%s: retry.attempts must be at least 1", name))
	}
	if p.Retry.BaseDelay <= 0 {
		errs = append(errs, fmt.Errorf("%s: retry.base_delay must be positive", name))
	}
	return errors.Join(errs...)
}

func (c CacheConfig) validate(name string) error {
	var errs []error
	if c.Size <= 0 {
		errs = append(errs, fmt.Errorf("%s: cache.size must be positive", name))
	}
	if c.TTL <= 0 {
		errs = append(errs, fmt.Errorf("%s: cache.ttl must be positive", name))
	}
	return errors.Join(errs...)
}

func (m MockProviderConfig) validate(name string) error {
	var errs []error
	if m.MinDelay < 0 || m.MaxDelay < m.MinDelay {
		errs = append(errs, fmt.Errorf("%s: delays must satisfy 0 <= min_delay <= max_delay", name))
	}
	if !(m.SuccessRate > 0 && m.SuccessRate <= 1) {
		errs = append(errs, fmt.Errorf("%s: success_rate must be above 0 and at most 1", name))
	}
	return errors.Join(errs...)
}
