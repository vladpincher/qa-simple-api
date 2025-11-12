package repo

import (
	"qa_simple_api/internal/models"

	"gorm.io/gorm"
)

type QuestionRepo struct {
	db *gorm.DB
}

func NewQuestionRepo(db *gorm.DB) *QuestionRepo {
	return &QuestionRepo{db: db}
}

func (r *QuestionRepo) Create(q *models.Question) error {
	return r.db.Create(q).Error
}

func (r *QuestionRepo) GetAll() ([]models.Question, error) {
	var qs []models.Question
	err := r.db.Find(&qs).Error
	return qs, err
}

func (r *QuestionRepo) GetByID(id uint) (models.Question, error) {
	var q models.Question
	err := r.db.Preload("Answers").First(&q, id).Error
	return q, err
}

func (r *QuestionRepo) Delete(id uint) error {
	return r.db.Delete(&models.Question{}, id).Error
}
