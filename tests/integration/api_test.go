package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"qa_simple_api/internal/db"
	"qa_simple_api/internal/models"
	"qa_simple_api/internal/server"
	"strconv"
	"testing"
)

func setupServer(t *testing.T) *server.Server {
	dbConn, err := db.Init("postgres://user:password@localhost:5433/qa_db?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to db: %v", err)
	}

	srv := server.NewServer(dbConn)
	return srv
}

func TestQuestionAnswerFlow(t *testing.T) {
	srv := setupServer(t)

	// Создаём вопрос
	qBody := `{"text":"Интеграционный вопрос"}`
	req := httptest.NewRequest(http.MethodPost, "/questions", bytes.NewBufferString(qBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.Router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", w.Code)
	}

	var q models.Question
	if err := json.NewDecoder(w.Body).Decode(&q); err != nil {
		t.Fatalf("failed to decode question: %v", err)
	}

	// Создаём ответ к вопросу
	aBody := `{"user_id":"550e8400-e29b-41d4-a716-446655440000","text":"Интеграционный ответ"}`
	url := "/questions/" + strconv.Itoa(int(q.ID)) + "/answers"
	req = httptest.NewRequest(http.MethodPost, url, bytes.NewBufferString(aBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	srv.Router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201 for answer, got %d", w.Code)
	}

	var a models.Answer
	if err := json.NewDecoder(w.Body).Decode(&a); err != nil {
		t.Fatalf("failed to decode answer: %v", err)
	}

	// Проверяем, что ответ привязан к вопросу
	req = httptest.NewRequest(http.MethodGet, "/questions/"+strconv.Itoa(int(q.ID)), nil)
	w = httptest.NewRecorder()
	srv.Router.ServeHTTP(w, req)

	var qWithAnswers struct {
		ID      uint            `json:"id"`
		Text    string          `json:"text"`
		Answers []models.Answer `json:"answers"`
	}
	if err := json.NewDecoder(w.Body).Decode(&qWithAnswers); err != nil {
		t.Fatalf("failed to decode question with answers: %v", err)
	}

	if len(qWithAnswers.Answers) == 0 {
		t.Fatal("expected at least one answer attached to question")
	}
}
