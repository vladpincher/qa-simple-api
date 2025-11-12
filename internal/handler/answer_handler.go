package handler

import (
	"encoding/json"
	"net/http"
	"qa_simple_api/internal/models"
	"qa_simple_api/internal/service"
	"strconv"
	"strings"
)

type AnswerHandler struct {
	service *service.AnswerService
}

func NewAnswerHandler(s *service.AnswerService) *AnswerHandler {
	return &AnswerHandler{service: s}
}

func (h *AnswerHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// убираем финальный слеш
	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	// POST /questions/{id}/answers
	case r.Method == http.MethodPost &&
		strings.HasPrefix(path, "/questions/") &&
		strings.HasSuffix(path, "/answers"):

		parts := strings.Split(path, "/")
		if len(parts) < 4 {
			http.NotFound(w, r)
			return
		}

		qID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "invalid question id", http.StatusBadRequest)
			return
		}

		h.Create(w, r, uint(qID))

	// GET /answers/{id} или DELETE /answers/{id}
	case strings.HasPrefix(path, "/answers/"):
		idStr := strings.TrimPrefix(path, "/answers/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid answer id", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.GetByID(w, r, uint(id))
		case http.MethodDelete:
			h.Delete(w, r, uint(id))
		default:
			http.NotFound(w, r)
		}

	default:
		http.NotFound(w, r)
	}
}

func (h *AnswerHandler) Create(w http.ResponseWriter, r *http.Request, questionID uint) {
	var a models.Answer
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	a.QuestionID = questionID

	if err := h.service.Create(&a); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(a)
}

func (h *AnswerHandler) GetByID(w http.ResponseWriter, r *http.Request, id uint) {
	a, err := h.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(a)
}

func (h *AnswerHandler) Delete(w http.ResponseWriter, r *http.Request, id uint) {
	if err := h.service.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
