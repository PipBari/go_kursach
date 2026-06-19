// Package handlers contains HTTP handlers.
package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"kursach_cars/internal/domain"
	"kursach_cars/internal/service"
)

type CarHandler struct {
	svc    *service.CarService
	logger *slog.Logger
}

func NewCarHandler(svc *service.CarService, logger *slog.Logger) *CarHandler {
	return &CarHandler{svc: svc, logger: logger}
}

func (h *CarHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Route("/{id}", func(r chi.Router) {
		r.Get("/", h.Get)
		r.Put("/", h.Update)
		r.Delete("/", h.Delete)
	})

	return r
}

func (h *CarHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.CarFilter{
		Search: r.URL.Query().Get("search"),
		Status: r.URL.Query().Get("status"),
		Limit:  queryInt(r, "limit", 20),
		Offset: queryInt(r, "offset", 0),
	}

	cars, err := h.svc.List(r.Context(), filter)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, cars)
}

func (h *CarHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid car ID")
		return
	}

	car, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, car)
}

func (h *CarHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateCarInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	car, err := h.svc.Create(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, car)
}

func (h *CarHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid car ID")
		return
	}

	var input domain.UpdateCarInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	car, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, car)
}

func (h *CarHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid car ID")
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CarHandler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		respondError(w, http.StatusNotFound, domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrProductionLineNotFound):
		respondError(w, http.StatusBadRequest, domain.ErrProductionLineNotFound.Error())
	case errors.Is(err, domain.ErrDuplicateVIN):
		respondError(w, http.StatusConflict, domain.ErrDuplicateVIN.Error())
	case errors.Is(err, domain.ErrProductionLineRequired),
		errors.Is(err, domain.ErrModelRequired),
		errors.Is(err, domain.ErrVINRequired),
		errors.Is(err, domain.ErrInvalidManufactureYear):
		respondError(w, http.StatusBadRequest, validationErrorMessage(err))
	default:
		h.logger.Error("internal error", slog.String("error", err.Error()))
		respondError(w, http.StatusInternalServerError, "internal server error")
	}
}

func validationErrorMessage(err error) string {
	switch {
	case errors.Is(err, domain.ErrProductionLineRequired):
		return domain.ErrProductionLineRequired.Error()
	case errors.Is(err, domain.ErrModelRequired):
		return domain.ErrModelRequired.Error()
	case errors.Is(err, domain.ErrVINRequired):
		return domain.ErrVINRequired.Error()
	case errors.Is(err, domain.ErrInvalidManufactureYear):
		return domain.ErrInvalidManufactureYear.Error()
	default:
		return err.Error()
	}
}

type ProductionLineHandler struct {
	svc    *service.ProductionLineService
	logger *slog.Logger
}

func NewProductionLineHandler(svc *service.ProductionLineService, logger *slog.Logger) *ProductionLineHandler {
	return &ProductionLineHandler{svc: svc, logger: logger}
}

func (h *ProductionLineHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.List)
	return r
}

func (h *ProductionLineHandler) List(w http.ResponseWriter, r *http.Request) {
	lines, err := h.svc.List(r.Context())
	if err != nil {
		h.logger.Error("internal error", slog.String("error", err.Error()))
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, lines)
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
		Code:    status,
	})
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}

func queryInt(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return n
}
