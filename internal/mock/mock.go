package mock

import (
	"context"
	_ "embed"
	"math/rand/v2"
	"time"

	"github.com/faisalmazid/bookcabin/internal/config"
	repoAirasia "github.com/faisalmazid/bookcabin/internal/repo/airasia"
	repoBatikAir "github.com/faisalmazid/bookcabin/internal/repo/batik_air"
	repoGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/repo/garuda_indonesia"
	repoLionAir "github.com/faisalmazid/bookcabin/internal/repo/lion_air"
)

var (
	//go:embed garuda_indonesia_search_response.json
	garudaIndonesiaResponse []byte
	//go:embed lion_air_search_response.json
	lionAirResponse []byte
	//go:embed batik_air_search_response.json
	batikAirResponse []byte
	//go:embed airasia_search_response.json
	airAsiaResponse []byte
)

type client struct {
	response []byte
	cfg      config.MockProviderConfig
	failure  error
}

func NewGarudaIndonesia(cfg config.MockProviderConfig) repoGarudaIndonesia.Client {
	return &client{response: garudaIndonesiaResponse, cfg: cfg, failure: repoGarudaIndonesia.ErrUnavailable}
}

func NewLionAir(cfg config.MockProviderConfig) repoLionAir.Client {
	return &client{response: lionAirResponse, cfg: cfg, failure: repoLionAir.ErrUnavailable}
}

func NewBatikAir(cfg config.MockProviderConfig) repoBatikAir.Client {
	return &client{response: batikAirResponse, cfg: cfg, failure: repoBatikAir.ErrUnavailable}
}

func NewAirAsia(cfg config.MockProviderConfig) repoAirasia.Client {
	return &client{response: airAsiaResponse, cfg: cfg, failure: repoAirasia.ErrUnavailable}
}

func (c *client) Fetch(ctx context.Context) ([]byte, error) {
	timer := time.NewTimer(c.cfg.MinDelay + rand.N(c.cfg.MaxDelay-c.cfg.MinDelay+1))
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
	}

	if rand.Float64() >= c.cfg.SuccessRate {
		return nil, c.failure
	}
	return c.response, nil
}
