package handler

import (
	"encoding/json"
	"net/http"
	"qa_simple_api/internal/models"
	"qa_simple_api/internal/service"
	"strconv"
	"strings"
)

type QuestionHandler struct {
	service *service.QuestionService
}

func NewQuestionHandler(s *service.QuestionService) *QuestionHandler {
	return &QuestionHandler{service: s}
}

func (h *QuestionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/questions":
		h.GetAll(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/questions":
		h.Create(w, r)
	case strings.HasPrefix(r.URL.Path, "/questions/"):
		idStr := strings.TrimPrefix(r.URL.Path, "/questions/")
		id, _ := strconv.Atoi(idStr)
		if r.Method == http.MethodGet {
			h.GetByID(w, r, uint(id))
		} else if r.Method == http.MethodDelete {
			h.Delete(w, r, uint(id))
		} else {
			http.NotFound(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func (h *QuestionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	qs, err := h.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(qs)
}

func (h *QuestionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var q models.Question
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if err := h.service.Create(&q); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(q)
}

func (h *QuestionHandler) GetByID(w http.ResponseWriter, r *http.Request, id uint) {
	q, err := h.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	json.NewEncoder(w).Encode(q)
}

func (h *QuestionHandler) Delete(w http.ResponseWriter, r *http.Request, id uint) {
	if err := h.service.Delete(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
