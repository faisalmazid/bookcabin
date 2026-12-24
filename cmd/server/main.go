package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	"github.com/faisalmazid/bookcabin/internal/config"
	"github.com/faisalmazid/bookcabin/internal/handler"
	"github.com/faisalmazid/bookcabin/internal/mock"
	repoAirasia "github.com/faisalmazid/bookcabin/internal/repo/airasia"
	repoBatikAir "github.com/faisalmazid/bookcabin/internal/repo/batik_air"
	repoGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/repo/garuda_indonesia"
	repoLionAir "github.com/faisalmazid/bookcabin/internal/repo/lion_air"
	"github.com/faisalmazid/bookcabin/internal/usecase"
)

func main() {
	configPath := flag.String("config", "cmd/config/config.yaml", "path to the config file")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log, *configPath); err != nil {
		log.Error("server stopped", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(log *slog.Logger, configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := &http.Server{
		Addr:         cfg.Server.Address,
		Handler:      newRouter(log, cfg),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	log.Info("server starting", slog.String("address", cfg.Server.Address))

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	log.Info("server shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

func newRouter(log *slog.Logger, cfg config.Config) http.Handler {
	garudaIndonesia := repoGarudaIndonesia.New(log, cfg.Providers.GarudaIndonesia, mock.NewGarudaIndonesia(cfg.Mock.GarudaIndonesia))
	lionAir := repoLionAir.New(log, cfg.Providers.LionAir, mock.NewLionAir(cfg.Mock.LionAir))
	batikAir := repoBatikAir.New(log, cfg.Providers.BatikAir, mock.NewBatikAir(cfg.Mock.BatikAir))
	airAsia := repoAirasia.New(log, cfg.Providers.AirAsia, mock.NewAirAsia(cfg.Mock.AirAsia))

	aggregator := aggregation.New(log, cfg.Aggregation, garudaIndonesia, lionAir, batikAir, airAsia)
	searchUsecase := usecase.New(cfg.BestValue, aggregator)
	searchHandler := handler.New(log, searchUsecase)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/flights/search", searchHandler.Search)
	mux.HandleFunc("POST /api/v1/flights/search/multi-city", searchHandler.SearchMultiCity)
	return mux
}
