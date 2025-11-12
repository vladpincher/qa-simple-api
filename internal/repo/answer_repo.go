package repo

import (
	"qa_simple_api/internal/models"

	"gorm.io/gorm"
)

type AnswerRepo struct {
	db *gorm.DB
}

func NewAnswerRepo(db *gorm.DB) *AnswerRepo {
	return &AnswerRepo{db: db}
}

func (r *AnswerRepo) Create(a *models.Answer) error {
	return r.db.Create(a).Error
}

func (r *AnswerRepo) GetByID(id uint) (models.Answer, error) {
	var a models.Answer
	err := r.db.First(&a, id).Error
	return a, err
}

func (r *AnswerRepo) Delete(id uint) error {
	return r.db.Delete(&models.Answer{}, id).Error
}
