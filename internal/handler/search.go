package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	"github.com/faisalmazid/bookcabin/internal/usecase"
)

const maxBodyBytes = 1 << 20

type errorResponse struct {
	Error   string   `json:"error"`
	Details []string `json:"details,omitempty"`
}

func (h *handler) Search(w http.ResponseWriter, r *http.Request) {
	var req searchRequest
	if !h.parse(w, r, &req) {
		return
	}
	result, err := h.usecase.Search(r.Context(), req.criteria(), req.Filters.filter(), req.sortBy())
	h.respondResult(w, r, result, err)
}

func (h *handler) SearchMultiCity(w http.ResponseWriter, r *http.Request) {
	var req multiCityRequest
	if !h.parse(w, r, &req) {
		return
	}
	result, err := h.usecase.SearchMultiCity(r.Context(), req.trips(), req.Filters.filter(), req.sortBy())
	h.respondResult(w, r, result, err)
}

func (h *handler) parse(w http.ResponseWriter, r *http.Request, req interface{ validate() []string }) bool {
	if err := decode(w, r, req); err != nil {
		h.respond(w, r, http.StatusBadRequest, errorResponse{Error: "invalid JSON body", Details: []string{err.Error()}})
		return false
	}
	if problems := req.validate(); len(problems) > 0 {
		h.respond(w, r, http.StatusBadRequest, errorResponse{Error: "invalid request", Details: problems})
		return false
	}
	return true
}

func (h *handler) respondResult(w http.ResponseWriter, r *http.Request, result any, err error) {
	switch {
	case err == nil:
		h.respond(w, r, http.StatusOK, result)
	case errors.Is(err, usecase.ErrInvalidSort):
		h.respond(w, r, http.StatusBadRequest, errorResponse{Error: "invalid request", Details: []string{err.Error()}})
	case errors.Is(err, aggregation.ErrAllProvidersFailed):
		h.respond(w, r, http.StatusBadGateway, errorResponse{Error: "no flight provider is available, please try again"})
	default:
		h.log.ErrorContext(r.Context(), "search failed", slog.Any("error", err))
		h.respond(w, r, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}

func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

func (h *handler) respond(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.log.WarnContext(r.Context(), "write response", slog.Any("error", err))
	}
}
