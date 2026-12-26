package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/abidalfrz/math-handwritten/internal/domain"
	"github.com/abidalfrz/math-handwritten/pkg/response"
)

const maxUploadSize = 5 << 20 // 5 MB

type PredictionHandler struct {
	svc domain.PredictionService
}

func NewPredictionHandler(svc domain.PredictionService) *PredictionHandler {
	return &PredictionHandler{svc: svc}
}

func (h *PredictionHandler) Predict(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		response.Error(w, http.StatusBadRequest, "file too large or invalid multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "missing 'file' field")
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		response.Error(w, http.StatusBadRequest, "invalid file type, please upload an image")
		return
	}

	pred, err := h.svc.PredictAndSave(r.Context(), header.Filename, file)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAIServiceFailed):
			slog.Error("ai service error", "err", err)
			response.Error(w, http.StatusBadGateway, "ai inference service unavailable")
		default:
			slog.Error("failed to predict and save", "err", err)
			response.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusCreated, pred)
}

func (h *PredictionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid prediction id")
		return
	}

	pred, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidRequest):
			response.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrPredictionNotFound):
			response.Error(w, http.StatusNotFound, "prediction not found")
		default:
			slog.Error("failed to get prediction", "err", err)
			response.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	response.JSON(w, http.StatusOK, pred)
}

func (h *PredictionHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	preds, err := h.svc.List(r.Context(), limit)
	if err != nil {
		slog.Error("failed to list predictions", "err", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, preds)
}