package server

import (
	"net/http"
	"qa_simple_api/internal/handler"
	"qa_simple_api/internal/repo"
	"qa_simple_api/internal/service"
	"strings"

	"gorm.io/gorm"
)

type Server struct {
	Router *http.ServeMux
}

func NewServer(db *gorm.DB) *Server {
	qRepo := repo.NewQuestionRepo(db)
	aRepo := repo.NewAnswerRepo(db)

	qService := service.NewQuestionService(qRepo)
	aService := service.NewAnswerService(aRepo, qRepo)

	qHandler := handler.NewQuestionHandler(qService)
	aHandler := handler.NewAnswerHandler(aService)

	mux := http.NewServeMux()

	// все вопросы (GET/POST /questions, GET/DELETE /questions/{id})
	mux.Handle("/questions", qHandler)
	mux.Handle("/questions/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/answers") {
			// отправляем в AnswerHandler
			aHandler.ServeHTTP(w, r)
			return
		}
		// иначе QuestionHandler
		qHandler.ServeHTTP(w, r)
	}))

	// ответы отдельно (GET/DELETE /answers/{id})
	mux.Handle("/answers/", aHandler)

	return &Server{Router: mux}
}
