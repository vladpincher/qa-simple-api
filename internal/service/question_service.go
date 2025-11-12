package service

import (
	"qa_simple_api/internal/models"
	"qa_simple_api/internal/repo"
)

type QuestionService struct {
	repo *repo.QuestionRepo
}

func NewQuestionService(r *repo.QuestionRepo) *QuestionService {
	return &QuestionService{repo: r}
}

func (s *QuestionService) Create(q *models.Question) error {
	return s.repo.Create(q)
}

func (s *QuestionService) GetAll() ([]models.Question, error) {
	return s.repo.GetAll()
}

func (s *QuestionService) GetByID(id uint) (models.Question, error) {
	return s.repo.GetByID(id)
}

func (s *QuestionService) Delete(id uint) error {
	return s.repo.Delete(id)
}
