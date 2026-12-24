package handler

import (
	"log/slog"
	"net/http"

	"github.com/faisalmazid/bookcabin/internal/usecase"
)

type HandlerInterface interface {
	Search(w http.ResponseWriter, r *http.Request)
	SearchMultiCity(w http.ResponseWriter, r *http.Request)
}

type handler struct {
	log     *slog.Logger
	usecase usecase.UsecaseInterface
}

func New(log *slog.Logger, usecase usecase.UsecaseInterface) HandlerInterface {
	return &handler{log: log, usecase: usecase}
}
