package mock

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/faisalmazid/bookcabin/internal/config"
	repoAirasia "github.com/faisalmazid/bookcabin/internal/repo/airasia"
	repoBatikAir "github.com/faisalmazid/bookcabin/internal/repo/batik_air"
	repoGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/repo/garuda_indonesia"
	repoLionAir "github.com/faisalmazid/bookcabin/internal/repo/lion_air"
)

func TestFetchReturnsResponseWithinDelay(t *testing.T) {
	cfg := config.MockProviderConfig{MinDelay: 50 * time.Millisecond, MaxDelay: 100 * time.Millisecond, SuccessRate: 1}
	clients := map[string]interface {
		Fetch(context.Context) ([]byte, error)
	}{
		"garuda_indonesia": NewGarudaIndonesia(cfg),
		"lion_air":         NewLionAir(cfg),
		"batik_air":        NewBatikAir(cfg),
		"airasia":          NewAirAsia(cfg),
	}
	for name, client := range clients {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				for range 100 {
					start := time.Now()
					body, err := client.Fetch(t.Context())
					if err != nil || !json.Valid(body) {
						t.Fatalf("got (%d bytes, %v), want valid JSON", len(body), err)
					}
					if took := time.Since(start); took < cfg.MinDelay || took > cfg.MaxDelay {
						t.Fatalf("took %v, want %v to %v", took, cfg.MinDelay, cfg.MaxDelay)
					}
				}
			})
		})
	}
}

func TestFetchFails(t *testing.T) {
	cfg := config.MockProviderConfig{SuccessRate: 0}
	tests := []struct {
		client interface {
			Fetch(context.Context) ([]byte, error)
		}
		want error
	}{
		{NewGarudaIndonesia(cfg), repoGarudaIndonesia.ErrUnavailable},
		{NewLionAir(cfg), repoLionAir.ErrUnavailable},
		{NewBatikAir(cfg), repoBatikAir.ErrUnavailable},
		{NewAirAsia(cfg), repoAirasia.ErrUnavailable},
	}
	for _, tt := range tests {
		if _, err := tt.client.Fetch(t.Context()); !errors.Is(err, tt.want) {
			t.Errorf("got %v, want %v", err, tt.want)
		}
	}
}

func TestFetchHonoursContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	client := NewAirAsia(config.MockProviderConfig{MinDelay: time.Hour, MaxDelay: time.Hour, SuccessRate: 1})
	if _, err := client.Fetch(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want Canceled", err)
	}
}
