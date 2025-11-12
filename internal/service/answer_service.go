package service

import (
	"errors"
	"qa_simple_api/internal/models"
	"qa_simple_api/internal/repo"
)

type AnswerService struct {
	answerRepo   *repo.AnswerRepo
	questionRepo *repo.QuestionRepo
}

func NewAnswerService(aRepo *repo.AnswerRepo, qRepo *repo.QuestionRepo) *AnswerService {
	return &AnswerService{answerRepo: aRepo, questionRepo: qRepo}
}

func (s *AnswerService) Create(a *models.Answer) error {
	// Проверяем, существует ли вопрос
	_, err := s.questionRepo.GetByID(a.QuestionID)
	if err != nil {
		return errors.New("question not found")
	}
	return s.answerRepo.Create(a)
}

func (s *AnswerService) GetByID(id uint) (models.Answer, error) {
	return s.answerRepo.GetByID(id)
}

func (s *AnswerService) Delete(id uint) error {
	return s.answerRepo.Delete(id)
}
